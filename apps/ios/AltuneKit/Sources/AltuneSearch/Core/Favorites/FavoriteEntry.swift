import Foundation

@dynamicMemberLookup
public struct FavoriteEntry: Equatable, Sendable {
    public let key: FavoriteKey
    public let ref: FavoriteRef

    package init(key: FavoriteKey, ref: FavoriteRef) {
        self.key = key
        self.ref = ref
    }

    public subscript<Value>(dynamicMember path: KeyPath<FavoriteRef, Value>) -> Value {
        ref[keyPath: path]
    }
}

public struct FavoriteList: Equatable, Sendable {
    public let entries: [FavoriteEntry]
    public let total: Int

    package init(entries: [FavoriteEntry], total: Int) {
        self.entries = entries
        self.total = total
    }

    package func keeping(_ keys: Set<FavoriteKey>?) -> FavoriteList {
        guard let keys else { return self }
        let kept = entries.filter { keys.contains($0.key) }
        return FavoriteList(entries: kept, total: total - (entries.count - kept.count))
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
}
