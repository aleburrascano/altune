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
    @ObservationIgnored private let fetches = ReadSite<RequestFailure?>()
    @ObservationIgnored private let writes: WriteMarks<FavoriteKey>

    nonisolated init(favorites: any FavoritesServer, readCounter: SharedReadCounter) {
        self.favorites = favorites
        reads = ReadQueue(readCounter: readCounter)
        writes = WriteMarks(readCounter: readCounter)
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
        let heart = HeartWrite.add
        return await writeHeart(key, heart) { writing throws(RequestFailure) in
            let outcome = try await favorites.add(ref, writing)
            show(key, isOn: heart.shown(after: outcome))
            adds = adds.after(outcome, adding: FavoriteEntry(key: key, ref: ref))
            return outcome
        }
    }

    func remove(
        _ ref: FavoriteRef, key: FavoriteKey, _ heart: HeartWrite
    ) async -> RequestFailure? {
        await writeHeart(key, heart) { writing throws(RequestFailure) in
            try await favorites.remove(ref, writing)
            show(key, isOn: heart.shown(after: nil))
            adds = adds.dropping([key])
        }.failure
    }

    private func writeHeart<Outcome>(
        _ key: FavoriteKey,
        _ heart: HeartWrite,
        send: (Writing) async throws(RequestFailure) -> Outcome
    ) async -> Result<Outcome, RequestFailure> {
        await writes.write(key) { writing in
            show(key, isOn: heart.shownFirst)
            do throws(RequestFailure) {
                let outcome = try await send(writing)
                removeFailures.keepFavorites(after: .wrote(key))
                return .success(outcome)
            } catch {
                show(key, isOn: heart.shownOnFailure)
                return .failure(error)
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
        FavoritesView.state(
            asked, newest: list, hearts: FavoriteHearts(keys: keys, adds: adds, removing: busy))
    }

    @discardableResult
    func read<Outcome>(
        at site: ReadSite<Outcome>, _ use: (Result<FavoriteList, RequestFailure>) -> Outcome
    ) async -> Outcome {
        await reads.run(at: site) { asked in await readOnce(asked, use) }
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
        await read(at: fetches) { answer in answer.failure }
    }

    private func listOnce() async -> Result<FavoriteList, RequestFailure> {
        await Result(asking: { () async throws(RequestFailure) in
            try await favorites.list()
        })
    }
}
