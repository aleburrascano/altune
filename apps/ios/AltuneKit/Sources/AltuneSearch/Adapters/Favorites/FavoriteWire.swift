import AltuneAPI

extension WireMapping {
    static func favorite(_ wire: Wire.FavoriteDTO) -> FavoriteEntry? {
        guard let key: FavoriteKey = id(wire.key) else { return nil }
        return FavoriteEntry(
            key: key,
            ref: FavoriteRef(
                kind: kind(wire.kind),
                title: wire.title,
                subtitle: nonEmpty(wire.subtitle),
                imageURL: webURL(wire.imageUrl),
                source: favoriteSource(wire),
                section: section(wire.kind))
        )
    }

    static func favoriteSource(_ wire: Wire.FavoriteDTO) -> HitSource? {
        guard let known = wire.provider.flatMap(provider), let externalID = wire.externalId,
            !externalID.isEmpty
        else { return nil }
        return HitSource(provider: known, externalID: ExternalID(externalID))
    }

    static func wireProvider(of source: HitSource) -> Wire.Provider? {
        Wire.Provider(rawValue: source.provider.name)
    }
}
