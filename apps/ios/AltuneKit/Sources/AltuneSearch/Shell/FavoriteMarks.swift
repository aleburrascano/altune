import AltuneShared
import Observation

@MainActor
@Observable
final class FavoriteMarks {
    private(set) var keys: Set<FavoriteKey>?
    private(set) var busy: Set<FavoriteKey> = []
    private var list: FavoriteList?
    private var adds = FavoriteAdds()
    private(set) var removeFailures = RowErrors()

    @ObservationIgnored private let favorites: any FavoritesServer
    @ObservationIgnored private let reads: ReadQueue
    @ObservationIgnored private let writes: WriteMarks<FavoriteKey>

    nonisolated init(favorites: any FavoritesServer, readClock: ReadClock) {
        self.favorites = favorites
        reads = ReadQueue(readClock: readClock)
        writes = WriteMarks(readClock: readClock)
    }

    func isOn(_ key: FavoriteKey?) -> Bool {
        FavoriteShown.isOn(key, in: keys)
    }

    var isLoaded: Bool {
        keys != nil
    }

    func isBusy(_ key: FavoriteKey?) -> Bool {
        key.map(busy.contains) ?? false
    }

    func begin(_ key: FavoriteKey) -> Bool {
        busy.insert(key).inserted
    }

    func end(_ key: FavoriteKey) {
        busy.remove(key)
    }

    func add(_ ref: FavoriteRef, key: FavoriteKey) async -> FavoriteAdded {
        await writes.write(key) { writing in
            let heart = HeartWrite.add
            show(key, isOn: heart.shownFirst)
            do throws(RequestFailure) {
                let outcome = try await favorites.add(ref, writing)
                show(key, isOn: heart.shown(after: outcome))
                removeFailures.keepFavorites(after: .wrote(key))
                adds = adds.after(outcome, adding: FavoriteEntry(key: key, ref: ref))
                return .success(outcome)
            } catch {
                show(key, isOn: heart.shownOnFailure)
                return .failure(error)
            }
        }
    }

    func remove(_ ref: FavoriteRef, key: FavoriteKey, showsFirst: Bool) async -> RequestFailure? {
        await writes.write(key) { writing in
            let heart = HeartWrite.remove(showsFirst: showsFirst)
            show(key, isOn: heart.shownFirst)
            do throws(RequestFailure) {
                try await favorites.remove(ref, writing)
                show(key, isOn: heart.shown(after: nil))
                removeFailures.keepFavorites(after: .wrote(key))
                adds = adds.dropping([key])
                return nil
            } catch {
                show(key, isOn: heart.shownOnFailure)
                return error
            }
        }
    }

    func setRemoveFailure(_ key: FavoriteKey, _ message: String?) {
        removeFailures.set(.favorite(key), message)
    }

    private func show(_ key: FavoriteKey, isOn: Bool?) {
        keys = FavoriteShown.keys(keys, showing: key, isOn: isOn)
    }

    func favorites(_ asked: Load<FavoriteList>) -> Load<FavoritesView> {
        FavoritesView.state(asked, newest: list, keys: keys, adds: adds)
    }

    @discardableResult
    func read<Outcome: SkippedRead & Sendable>(
        fileID: String = #fileID,
        line: Int = #line,
        column: Int = #column,
        _ use: (Result<FavoriteList, RequestFailure>) -> Outcome
    ) async -> Outcome {
        await reads.run(fileID: fileID, line: line, column: column) { asked in
            await readOnce(asked, use)
        }
    }

    private func readOnce<Outcome>(
        _ asked: ReadAsked, _ use: (Result<FavoriteList, RequestFailure>) -> Outcome
    ) async -> Outcome {
        let answer = await listOnce()
        if case .success(let found) = answer {
            let listed = Set(found.entries.map(\.key))
            keys = writes.shown(listed: listed, over: keys, asked: asked)
            let answering = writes.answered(by: asked, among: removeFailures.favoriteKeys)
            removeFailures.keepFavorites(after: .read(listed: listed, answering: Set(answering)))
            adds = adds.dropping(writes.answered(by: asked, among: adds.keys))
            list = found
        }
        return use(answer)
    }

    func fetch() async -> RequestFailure? {
        await read { answer in
            guard case .failure(let failure) = answer else { return nil }
            return failure
        }
    }

    private func listOnce() async -> Result<FavoriteList, RequestFailure> {
        do throws(RequestFailure) {
            return .success(try await favorites.list())
        } catch {
            return .failure(error)
        }
    }
}
