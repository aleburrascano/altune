package struct RowErrors: Equatable, Sendable {
    package enum Key: Hashable, Sendable {
        case save(SaveKey)
        case favorite(FavoriteKey)
        case favoriteList
    }

    private var shown: [(key: Key, message: String)] = []

    package init() {}

    package var latest: String? {
        shown.last?.message
    }

    package func message(for key: Key) -> String? {
        shown.last { $0.key == key }?.message
    }

    package func message(save: SaveKey, favorite: FavoriteKey?) -> String? {
        message(for: .save(save)) ?? favorite.flatMap { message(for: .favorite($0)) }
    }

    package mutating func set(_ key: Key, _ message: String?) {
        shown.removeAll { $0.key == key }
        if let message { shown.append((key, message)) }
    }

    package static func == (left: RowErrors, right: RowErrors) -> Bool {
        left.shown.map(\.key) == right.shown.map(\.key)
            && left.shown.map(\.message) == right.shown.map(\.message)
    }
}
