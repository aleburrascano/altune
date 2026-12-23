import AltuneShared
import Foundation

@dynamicMemberLookup
public struct FavoriteEntry: Equatable, Sendable {
    public let key: FavoriteKey
    package let ref: FavoriteRef

    package init(key: FavoriteKey, ref: FavoriteRef) {
        self.key = key
        self.ref = ref
    }

    public subscript<Value>(dynamicMember path: KeyPath<FavoriteRef, Value>) -> Value {
        ref[keyPath: path]
    }
}

package struct FavoriteList: Equatable, Sendable {
    package let entries: [FavoriteEntry]
    package let total: Int

    package init(entries: [FavoriteEntry], total: Int) {
        self.entries = entries
        self.total = total
    }

    package func shown(keys: Set<FavoriteKey>?, adds: FavoriteAdds) -> FavoriteList {
        guard let keys else { return self }
        let kept = entries.filter { keys.contains($0.key) }
        let listed = Set(entries.map(\.key))
        let landed = adds.entries.filter { keys.contains($0.key) && !listed.contains($0.key) }
        return FavoriteList(
            entries: landed + kept, total: total - (entries.count - kept.count) + landed.count)
    }
}

package struct FavoriteAdds: Equatable, Sendable {
    fileprivate private(set) var entries: [FavoriteEntry] = []

    package init() {}

    package var keys: [FavoriteKey] {
        entries.map(\.key)
    }

    package func after(_ outcome: FavoriteAddOutcome, adding entry: FavoriteEntry) -> FavoriteAdds {
        guard outcome.keepsEntry else { return self }
        var next = dropping([entry.key])
        next.entries.insert(entry, at: 0)
        return next
    }

    package func dropping(_ keys: [FavoriteKey]) -> FavoriteAdds {
        let dropped = Set(keys)
        var next = self
        next.entries = entries.filter { !dropped.contains($0.key) }
        return next
    }
}

package struct FavoriteHearts: Equatable, Sendable {
    let keys: Set<FavoriteKey>?
    let adds: FavoriteAdds
    let removing: Set<FavoriteKey>

    package init(keys: Set<FavoriteKey>?, adds: FavoriteAdds, removing: Set<FavoriteKey>) {
        self.keys = keys
        self.adds = adds
        self.removing = removing
    }
}

extension FavoriteAddOutcome {
    fileprivate var keepsEntry: Bool {
        switch self {
        case .added:
            return true
        case .full:
            return false
        }
    }
}

extension FavoritesView {
    package static func state(
        _ asked: Load<FavoriteList>, newest: FavoriteList?, hearts: FavoriteHearts
    ) -> Load<FavoritesView> {
        asked.map { own in
            FavoritesView(
                list: (newest ?? own).shown(keys: hearts.keys, adds: hearts.adds),
                removing: hearts.removing)
        }
    }
}

public struct FavoriteRef: Equatable, Sendable {
    package let kind: HitKind
    public let title: String
    public package(set) var subtitle: String?
    public package(set) var imageURL: URL?
    package var source: HitSource?
    public package(set) var section: FavoriteSection?

    package init(kind: HitKind, title: String, _ fill: (inout Self) -> Void = { _ in }) {
        self.kind = kind
        self.title = title
        fill(&self)
        section = section ?? FavoriteSection(kind)
    }
}

package enum FavoriteShown {
    package static func isOn(_ key: FavoriteKey?, in keys: Set<FavoriteKey>?) -> Bool {
        guard let key, let keys else { return false }
        return keys.contains(key)
    }

    package static func keys(
        _ keys: Set<FavoriteKey>?, showing key: FavoriteKey, isOn: Bool?
    ) -> Set<FavoriteKey>? {
        guard let isOn else { return keys }
        return isOn ? (keys ?? []).union([key]) : (keys ?? []).subtracting([key])
    }
}

package enum HeartWrite: Equatable, Sendable {
    case add
    case removeFromRow
    case removeFromList

    package var shownFirst: Bool? {
        switch self {
        case .add: true
        case .removeFromRow: false
        case .removeFromList: nil
        }
    }

    package func shown(after outcome: FavoriteAddOutcome?) -> Bool {
        switch self {
        case .add: outcome?.keepsEntry ?? true
        case .removeFromRow, .removeFromList: false
        }
    }

    package var shownOnFailure: Bool? {
        switch self {
        case .add: false
        case .removeFromRow: true
        case .removeFromList: nil
        }
    }
}
