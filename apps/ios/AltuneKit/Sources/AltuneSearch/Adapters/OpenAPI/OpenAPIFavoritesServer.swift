import AltuneAPI
import AltuneShared

struct OpenAPIFavoritesServer: FavoritesServer {
    let api: SearchAPI

    func list() async throws(RequestFailure) -> FavoriteList {
        let wire = try await api.call {
            try await api.client.getV1DiscoveryFavorites(.init()).ok.body.json
        }
        let entries = wire.items.compactMap(WireMapping.favorite)
        return FavoriteList(entries: entries, total: wire.total)
    }

    func add(_ ref: FavoriteRef) async throws(RequestFailure) -> FavoriteAddOutcome {
        let input = Operations.PutV1DiscoveryFavorites.Input(body: .json(Self.body(ref)))
        do throws(RequestFailure) {
            _ = try await api.call { try await api.client.putV1DiscoveryFavorites(input).ok }
            return .added
        } catch .refused(.conflict) {
            return .full
        }
    }

    func remove(_ ref: FavoriteRef) async throws(RequestFailure) {
        let input = Operations.DeleteV1DiscoveryFavorites.Input(body: .json(Self.body(ref)))
        _ = try await api.call { try await api.client.deleteV1DiscoveryFavorites(input).noContent }
    }

    private static func body(_ ref: FavoriteRef) -> Wire.FavoriteRequest {
        let source = wireSource(ref.source)
        return Wire.FavoriteRequest(
            externalId: source?.externalID,
            imageUrl: ref.imageURL?.absoluteString,
            kind: (ref.section.map(WireMapping.name) ?? WireMapping.name(ref.kind)).rawValue,
            provider: source?.provider,
            subtitle: ref.subtitle ?? "",
            title: ref.title
        )
    }

    private static func wireSource(
        _ source: HitSource?
    ) -> (provider: Wire.Provider, externalID: String)? {
        guard let source, !source.externalID.value.isEmpty,
            let provider = Wire.Provider(rawValue: source.provider), provider != .unknown
        else { return nil }
        return (provider, source.externalID.value)
    }
}
