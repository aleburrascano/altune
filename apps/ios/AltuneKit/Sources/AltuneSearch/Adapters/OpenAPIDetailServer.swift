import AltuneAPI
import AltuneShared

struct OpenAPIDetailServer: DetailServer {
    static let artistAlbumsLimit = 50
    static let artistTracksLimit = 10
    static let libraryTrackLimit = 100

    let api: SearchAPI

    func albumTracks(
        of source: HitSource,
        hint: AlbumHint
    ) async throws(RequestFailure) -> HitList {
        let input = Operations.GetV1DiscoveryAlbumsProviderExternalIdTracks.Input(
            path: .init(provider: source.provider, externalId: source.externalID),
            query: .init(artist: hint.artist, title: hint.title)
        )
        let wire = try await api.call {
            try await api.client.getV1DiscoveryAlbumsProviderExternalIdTracks(input).ok.body.json
        }
        return WireMapping.hitList(wire)
    }

    func relatedTracks(of source: HitSource) async throws(RequestFailure) -> HitList {
        let input = Operations.GetV1DiscoveryTracksProviderExternalIdRelated.Input(
            path: .init(provider: source.provider, externalId: source.externalID)
        )
        let wire = try await api.call {
            try await api.client.getV1DiscoveryTracksProviderExternalIdRelated(input).ok.body.json
        }
        return WireMapping.hitList(wire)
    }

    func artistContent(of source: HitSource) async throws(RequestFailure) -> ArtistContent {
        let input = Operations.GetV1DiscoveryArtistsProviderExternalIdContent.Input(
            path: .init(provider: source.provider, externalId: source.externalID),
            query: .init(albumsLimit: Self.artistAlbumsLimit, tracksLimit: Self.artistTracksLimit)
        )
        let wire = try await api.call {
            try await api.client.getV1DiscoveryArtistsProviderExternalIdContent(input).ok.body.json
        }
        return ArtistContent(
            topTracks: WireMapping.hitList(wire.topTracks),
            albums: WireMapping.hitList(wire.albums)
        )
    }

    func artistUnreleased(
        of source: HitSource,
        artistName: String
    ) async throws(RequestFailure) -> UnreleasedList {
        let input = Operations.GetV1DiscoveryArtistsProviderExternalIdUnreleased.Input(
            path: .init(provider: source.provider, externalId: source.externalID),
            query: .init(name: artistName)
        )
        let wire = try await api.call {
            try await api.client.getV1DiscoveryArtistsProviderExternalIdUnreleased(input)
                .ok.body.json
        }
        return UnreleasedList(
            items: wire.items.map { WireMapping.unreleased($0) },
            isPending: wire.pending
        )
    }

    func libraryTracks(_ filter: LibraryFilter) async throws(RequestFailure) -> LibraryTrackPage {
        var query = Operations.GetV1Tracks.Input.Query(limit: Self.libraryTrackLimit)
        switch filter {
        case .album(let identityKey):
            query.albumKey = identityKey
        case .artist(let identityKey):
            query.artistKey = identityKey
        }
        let input = Operations.GetV1Tracks.Input(query: query)
        let wire = try await api.call { try await api.client.getV1Tracks(input).ok.body.json }
        return LibraryTrackPage(
            items: wire.items.map(WireMapping.libraryTrack),
            total: wire.total,
            hasMore: wire.hasMore
        )
    }
}
