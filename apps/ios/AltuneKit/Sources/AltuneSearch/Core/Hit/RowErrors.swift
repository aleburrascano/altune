package struct RowErrors: Equatable, Sendable {
    package enum Key: Hashable, Sendable {
        case save(SaveKey)
        case favorite(FavoriteKey)
        case favoriteList
    }

    private var shown: [(key: Key, message: String)] = []
    private var readFailures: Set<SaveKey> = []

    package init() {}

    package var latest: String? {
        shown.last?.message
    }

    package func latest(listed view: FavoritesView?) -> String? {
        let listed = Set((view?.groups ?? []).flatMap(\.entries).map(\.key))
        return shown.last { shown in
            guard case .favorite(let key) = shown.key else { return false }
            return listed.contains(key)
        }?.message
    }

    package func message(for key: Key) -> String? {
        shown.last { $0.key == key }?.message
    }

    package func message(save: SaveKey, favorite: FavoriteKey?) -> String? {
        message(for: .save(save)) ?? favorite.flatMap { message(for: .favorite($0)) }
    }

    package mutating func set(_ key: Key, _ message: String?) {
        shown.removeAll { $0.key == key }
        if case .save(let save) = key { readFailures.remove(save) }
        if let message { shown.append((key, message)) }
    }

    package enum FavoriteSettled: Sendable {
        case read(listed: Set<FavoriteKey>, answering: Set<FavoriteKey>)
        case wrote(FavoriteKey)
    }

    package var favoriteKeys: [FavoriteKey] {
        shown.compactMap { shown in
            guard case .favorite(let key) = shown.key else { return nil }
            return key
        }
    }

    package mutating func keepFavorites(after settled: FavoriteSettled) {
        shown.removeAll { shown in
            guard case .favorite(let key) = shown.key else { return false }
            switch settled {
            case .read(let listed, let answering):
                return answering.contains(key) && !listed.contains(key)
            case .wrote(let written): return key == written
            }
        }
    }

    package mutating func setReadFailure(_ save: SaveKey, _ message: String?) {
        guard let message else { return }
        set(.save(save), message)
        readFailures.insert(save)
    }

    package mutating func clearReadFailure(_ save: SaveKey) {
        guard readFailures.contains(save) else { return }
        set(.save(save), nil)
    }

    package static func == (left: RowErrors, right: RowErrors) -> Bool {
        left.shown.map(\.key) == right.shown.map(\.key)
            && left.shown.map(\.message) == right.shown.map(\.message)
            && left.readFailures == right.readFailures
    }
}
