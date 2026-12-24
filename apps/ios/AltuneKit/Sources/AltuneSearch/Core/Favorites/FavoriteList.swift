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
