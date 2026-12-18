import Foundation

public struct FavoriteEntry: Equatable, Sendable {
    public let key: FavoriteKey
    public let kind: HitKind
    public let title: String
    public let subtitle: String?
    public let imageURL: URL?
    public let source: HitSource?
    public let section: FavoriteSection?

    package init(
        key: FavoriteKey,
        kind: HitKind,
        title: String,
        subtitle: String?,
        imageURL: URL?,
        source: HitSource? = nil,
        section: FavoriteSection? = nil
    ) {
        self.key = key
        self.kind = kind
        self.title = title
        self.subtitle = subtitle
        self.imageURL = imageURL
        self.source = source
        self.section = section ?? FavoriteSection(kind)
    }
}

public struct FavoriteList: Equatable, Sendable {
    public let entries: [FavoriteEntry]
    public let total: Int

    package init(entries: [FavoriteEntry], total: Int) {
        self.entries = entries
        self.total = total
    }
}

public struct FavoriteRef: Equatable, Sendable {
    public let kind: HitKind
    public let title: String
    public let subtitle: String?
    public let imageURL: URL?
    public let source: HitSource?
    public let section: FavoriteSection?

    package init(
        kind: HitKind,
        title: String,
        subtitle: String?,
        imageURL: URL?,
        source: HitSource? = nil,
        section: FavoriteSection? = nil
    ) {
        self.kind = kind
        self.title = title
        self.subtitle = subtitle
        self.imageURL = imageURL
        self.source = source
        self.section = section ?? FavoriteSection(kind)
    }

    package init(_ entry: FavoriteEntry) {
        self.init(
            kind: entry.kind, title: entry.title, subtitle: entry.subtitle,
            imageURL: entry.imageURL, source: entry.source, section: entry.section)
    }

    var wireKind: String {
        section?.rawValue ?? kind.rawValue
    }
}
