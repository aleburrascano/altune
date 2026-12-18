import AltuneShared
import Observation

@MainActor
@Observable
final class FavoriteMarks {
    private(set) var keys: Set<FavoriteKey>?
    private(set) var busy: Set<FavoriteKey> = []

    @ObservationIgnored let favorites: any FavoritesServer
    @ObservationIgnored private var listsAsked = 0
    @ObservationIgnored private var listShown = 0

    nonisolated init(favorites: any FavoritesServer) {
        self.favorites = favorites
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

    func showAdded(_ key: FavoriteKey) {
        keys = (keys ?? []).union([key])
    }

    func showRemoved(_ key: FavoriteKey) {
        keys = (keys ?? []).subtracting([key])
    }

    func list() async throws(RequestFailure) -> FavoriteList {
        listsAsked += 1
        let asked = listsAsked
        let list = try await favorites.list()
        if asked > listShown {
            listShown = asked
            keys = Set(list.entries.map(\.key))
        }
        return list
    }

    func fetch() async -> RequestFailure? {
        do throws(RequestFailure) {
            _ = try await list()
            return nil
        } catch {
            return error
        }
    }
}
