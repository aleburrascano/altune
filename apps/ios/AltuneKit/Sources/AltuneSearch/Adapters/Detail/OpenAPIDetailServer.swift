import AltuneAPI
import AltuneShared
import OpenAPIRuntime

struct OpenAPIDetailServer: DetailServer {
    static let artistAlbumsLimit = 50
    static let artistTracksLimit = 10

    let api: SearchAPI

    func albumPage(of source: HitSource) async throws(RequestFailure) -> AlbumPage? {
        guard source.provider == .youtube else { return nil }
        let input = Operations.GetV1SearchAlbumsAlbum.Input(
            path: .init(album: source.externalID.value))
        do throws(RequestFailure) {
            let wire = try await api.call {
                try await api.client.getV1SearchAlbumsAlbum(input).ok.body.json
            }
            return WireMapping.albumPage(wire)
        } catch .refused(.notFound), .refused(.rejected) {
            return nil
        }
    }

    func artistContent(of source: HitSource) async throws(RequestFailure) -> ArtistContent {
        let input = Operations.GetV1DiscoveryArtistsProviderExternalIdContent.Input(
            path: .init(provider: source.provider.name, externalId: source.externalID.value),
            query: .init(albumsLimit: Self.artistAlbumsLimit, tracksLimit: Self.artistTracksLimit)
        )
        return try await api.read(
            {
                try await api.client.getV1DiscoveryArtistsProviderExternalIdContent(input)
                    .ok.body.json
            },
            as: WireMapping.artistContent,
            unserved: ArtistContent(topTracks: .unserved, albums: .unserved))
    }

    func artistPage(of source: HitSource) async throws(RequestFailure) -> ArtistPage {
        .served([])
    }

    func artistUnreleased(
        of source: HitSource,
        artistName: String,
        matching query: String
    ) async throws(RequestFailure) -> UnreleasedList {
        let input = Operations.GetV1DiscoveryArtistsProviderExternalIdUnreleased.Input(
            path: .init(provider: source.provider.name, externalId: source.externalID.value),
            query: .init(name: artistName, q: query.isEmpty ? nil : query)
        )
        return try await api.read(
            {
                try await api.client.getV1DiscoveryArtistsProviderExternalIdUnreleased(input)
                    .ok.body.json
            },
            as: WireMapping.unreleasedList, unserved: .unserved)
    }

    func libraryTracks(
        _ filter: LibraryFilter,
        _ page: LibraryPageRequest
    ) async throws(RequestFailure) -> LibraryTrackPage {
        var query = Operations.GetV1Tracks.Input.Query(limit: page.limit, offset: page.offset)
        switch filter {
        case .album(let identityKey):
            query.albumKey = identityKey.value
        case .artist(let identityKey):
            query.artistKey = identityKey.value
        }
        let input = Operations.GetV1Tracks.Input(query: query)
        let wire = try await api.call { try await api.client.getV1Tracks(input).ok.body.json }
        return LibraryTrackPage(
            items: wire.items.map(WireMapping.libraryTrack),
            total: wire.total
        )
    }

    func reportWrongAlbum(
        _ report: WrongAlbumReport, _ writing: Writing
    ) async throws(RequestFailure) {
        let payload = Wire.EventPayloadDTO(
            resultSignature: report.resultSignature?.value,
            additionalProperties: try Self.details(of: report)
        )
        let body = Wire.DiscoveryEventRequest(
            clientOccurredAt: report.occurredAt.ISO8601Format(),
            eventId: report.eventID.value,
            payload: payload,
            _type: .wrongAlbum
        )
        _ = try await api.call {
            try await api.client.postV1SearchEvents(.init(body: .json(body))).noContent
        }
    }

    private static func details(
        of report: WrongAlbumReport
    ) throws(RequestFailure) -> OpenAPIObjectContainer {
        let fields: [String: String?] = [
            "kind": WireMapping.name(report.kind).rawValue,
            "provider": report.provider?.name,
            "external_id": report.externalID?.value,
        ]
        do {
            return try OpenAPIObjectContainer(unvalidatedValue: fields.compactMapValues { $0 })
        } catch {
            throw RequestFailure(from: error)
        }
    }
}
