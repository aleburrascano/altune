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
