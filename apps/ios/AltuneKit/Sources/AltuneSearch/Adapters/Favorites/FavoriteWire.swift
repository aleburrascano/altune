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
                section: section(wire.kind))
        )
    }

    static func favoriteSource(_ wire: Wire.FavoriteDTO) -> HitSource? {
        knownSource(provider: wire.provider, externalID: wire.externalId).map {
            HitSource(provider: $0.provider.rawValue, externalID: ExternalID($0.externalID))
        }
    }

    static func favoriteSource(
        _ source: HitSource?
    ) -> (provider: Wire.Provider, externalID: String)? {
        source.flatMap {
            knownSource(
                provider: Wire.Provider(rawValue: $0.provider), externalID: $0.externalID.value)
        }
    }

    private static func knownSource(
        provider: Wire.Provider?, externalID: String?
    ) -> (provider: Wire.Provider, externalID: String)? {
        guard let provider, provider != .unknown, let externalID, !externalID.isEmpty
        else { return nil }
        return (provider, externalID)
    }
}
