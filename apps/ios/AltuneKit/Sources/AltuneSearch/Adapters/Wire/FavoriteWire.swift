import AltuneAPI

extension WireMapping {
    static func favorite(_ wire: Wire.FavoriteDTO) -> FavoriteEntry? {
        guard let key: FavoriteKey = id(wire.key) else { return nil }
        return FavoriteEntry(
            key: key,
            ref: FavoriteRef(
                kind: kind(wire.kind),
                title: wire.title,
                subtitle: wire.subtitle,
                imageURL: webURL(wire.imageUrl),
                source: favoriteSource(wire),
                section: FavoriteSection(rawValue: wire.kind.rawValue))
        )
    }

    static func favoriteSource(_ wire: Wire.FavoriteDTO) -> HitSource? {
        guard let provider = wire.provider, provider != .unknown,
            let externalID = wire.externalId, !externalID.isEmpty
        else { return nil }
        return HitSource(provider: provider.rawValue, externalID: ExternalID(externalID))
    }
}
