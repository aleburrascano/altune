package struct RowErrors: Equatable, Sendable {
    package enum Key: Hashable, Sendable {
        case save(SaveKey)
        case favorite(FavoriteKey)
        case favoriteList
    }

    private struct Shown: Equatable, Sendable {
        let message: String
        let order: Int
    }

    private var shown: [Key: Shown] = [:]
    private var lastOrder = 0
    private var readFailures: Set<SaveKey> = []

    package init() {}

    package func latest(listed view: FavoritesView?) -> String? {
        let listed = (view?.groups ?? []).flatMap(\.entries).map(\.key)
        return listed.compactMap { shown[.favorite($0)] }.max { $0.order < $1.order }?.message
    }

    package func message(for key: Key) -> String? {
        shown[key]?.message
    }

    package func message(save: SaveKey, favorite: FavoriteKey?) -> String? {
        message(for: .save(save)) ?? favorite.flatMap { message(for: .favorite($0)) }
    }

    package mutating func set(_ key: Key, _ message: String?) {
        shown[key] = nil
        if case .save(let save) = key { readFailures.remove(save) }
        guard let message else { return }
        lastOrder += 1
        shown[key] = Shown(message: message, order: lastOrder)
    }

    package enum FavoriteSettled: Sendable {
        case read(listed: Set<FavoriteKey>, answering: Set<FavoriteKey>)
        case wrote(FavoriteKey)
    }

    package var favoriteKeys: [FavoriteKey] {
        inOrder.compactMap { key, _ in
            guard case .favorite(let favorite) = key else { return nil }
            return favorite
        }
    }

    package mutating func keepFavorites(after settled: FavoriteSettled) {
        shown = shown.filter { key, _ in
            guard case .favorite(let favorite) = key else { return true }
            switch settled {
            case .read(let listed, let answering):
                return !answering.contains(favorite) || listed.contains(favorite)
            case .wrote(let written): return favorite != written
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

    private var inOrder: [(key: Key, message: String)] {
        shown.sorted { $0.value.order < $1.value.order }.map { ($0.key, $0.value.message) }
    }

    package static func == (left: RowErrors, right: RowErrors) -> Bool {
        left.inOrder.map(\.key) == right.inOrder.map(\.key)
            && left.inOrder.map(\.message) == right.inOrder.map(\.message)
            && left.readFailures == right.readFailures
    }
}
