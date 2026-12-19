import AltuneShared
import Observation

@MainActor
@Observable
final class FavoriteMarks {
    private(set) var keys: Set<FavoriteKey>?
    private(set) var busy: Set<FavoriteKey> = []

    @ObservationIgnored let favorites: any FavoritesServer
    @ObservationIgnored private let reads: ReadQueue

    nonisolated init(favorites: any FavoritesServer) {
        self.favorites = favorites
        reads = ReadQueue()
    }

    func isOn(_ key: FavoriteKey?) -> Bool {
        guard let key, let keys else { return false }
        return keys.contains(key)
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

    func show(_ key: FavoriteKey, isOn: Bool) {
        if isOn {
            showAdded(key)
        } else {
            showRemoved(key)
        }
    }

    func showAdded(_ key: FavoriteKey) {
        keys = (keys ?? []).union([key])
    }

    func showRemoved(_ key: FavoriteKey) {
        keys = (keys ?? []).subtracting([key])
    }

    var waitingReads: Int {
        reads.waiting
    }

    func read<Outcome>(
        _ use: (Result<FavoriteList, RequestFailure>) -> Outcome
    ) async -> Outcome {
        await reads.run {
            let answer = await listOnce()
            if case .success(let list) = answer { keys = Set(list.entries.map(\.key)) }
            return use(answer)
        }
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
