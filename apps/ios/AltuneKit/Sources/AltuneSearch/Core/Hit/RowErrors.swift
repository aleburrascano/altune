struct RowErrors: Equatable, Sendable {
    enum Key: Hashable, Sendable {
        case save(SaveKey)
        case favorite(FavoriteKey)
        case favoriteList
    }

    private var shown: [(key: Key, message: String)] = []

    var latest: String? {
        shown.last?.message
    }

    func message(for key: Key) -> String? {
        shown.last { $0.key == key }?.message
    }

    mutating func set(_ key: Key, _ message: String?) {
        shown.removeAll { $0.key == key }
        if let message { shown.append((key, message)) }
    }

    static func == (left: RowErrors, right: RowErrors) -> Bool {
        left.shown.map(\.key) == right.shown.map(\.key)
            && left.shown.map(\.message) == right.shown.map(\.message)
    }
}
