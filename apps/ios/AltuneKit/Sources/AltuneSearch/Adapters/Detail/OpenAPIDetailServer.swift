import AltuneAPI
import AltuneShared
import OpenAPIRuntime

struct OpenAPIDetailServer: DetailServer {
    static let artistAlbumsLimit = 50
    static let artistTracksLimit = 10
    static let albumTracksLimit = 250
    static let relatedTracksLimit = 20

    let api: SearchAPI

    func albumTracks(
        of source: HitSource,
        hint: AlbumHint
    ) async throws(RequestFailure) -> HitList {
        let input = Operations.GetV1DiscoveryAlbumsProviderExternalIdTracks.Input(
            path: .init(provider: source.provider.name, externalId: source.externalID.value),
            query: .init(artist: hint.artist, limit: Self.albumTracksLimit, title: hint.title)
        )
        do throws(RequestFailure) {
            let wire = try await api.call {
                try await api.client.getV1DiscoveryAlbumsProviderExternalIdTracks(input).ok.body
                    .json
            }
            return WireMapping.hitList(wire)
        } catch .refused(.notFound) {
            return .unserved
        }
    }

    func relatedTracks(of source: HitSource) async throws(RequestFailure) -> HitList {
        let input = Operations.GetV1DiscoveryTracksProviderExternalIdRelated.Input(
            path: .init(provider: source.provider.name, externalId: source.externalID.value),
            query: .init(limit: Self.relatedTracksLimit)
        )
        do throws(RequestFailure) {
            let wire = try await api.call {
                try await api.client.getV1DiscoveryTracksProviderExternalIdRelated(input).ok.body
                    .json
            }
            return WireMapping.hitList(wire)
        } catch .refused(.notFound) {
            return .unserved
        }
    }

    func artistContent(of source: HitSource) async throws(RequestFailure) -> ArtistContent {
        let input = Operations.GetV1DiscoveryArtistsProviderExternalIdContent.Input(
            path: .init(provider: source.provider.name, externalId: source.externalID.value),
            query: .init(albumsLimit: Self.artistAlbumsLimit, tracksLimit: Self.artistTracksLimit)
        )
        let wire: Wire.ArtistContentResponseDTO
        do throws(RequestFailure) {
            wire = try await api.call {
                try await api.client.getV1DiscoveryArtistsProviderExternalIdContent(input).ok.body
                    .json
            }
        } catch .refused(.notFound) {
            return ArtistContent(topTracks: .unserved, albums: .unserved)
        }
        return ArtistContent(
            topTracks: WireMapping.hitList(wire.topTracks),
            albums: WireMapping.hitList(wire.albums)
        )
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
        let wire: Wire.UnreleasedResponseDTO
        do throws(RequestFailure) {
            wire = try await api.call {
                try await api.client.getV1DiscoveryArtistsProviderExternalIdUnreleased(input)
                    .ok.body.json
            }
        } catch .refused(.notFound) {
            return .unserved
        }
        return UnreleasedList(
            items: wire.items.map { WireMapping.unreleased($0) },
            outcome: wire.pending ? .pending : .answered
        )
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

    func releaseYear(of lookup: EnrichmentLookup) async throws(RequestFailure) -> Int? {
        let input = Operations.GetV1DiscoveryEnrichment.Input(
            query: .init(
                kind: WireMapping.name(lookup.kind).rawValue,
                mbid: lookup.mbid?.value,
                subtitle: lookup.subtitle,
                title: lookup.title
            )
        )
        let wire = try await api.call {
            try await api.client.getV1DiscoveryEnrichment(input).ok.body.json
        }
        return wire.hasContent && wire.year > 0 ? wire.year : nil
    }

    func guestArtists(of lookup: EnrichmentLookup) async throws(RequestFailure) -> [String] {
        let input = Operations.GetV1DiscoveryEnrichmentDeezer.Input(
            query: .init(
                kind: WireMapping.name(lookup.kind).rawValue, subtitle: lookup.subtitle,
                title: lookup.title)
        )
        let wire = try await api.call {
            try await api.client.getV1DiscoveryEnrichmentDeezer(input).ok.body.json
        }
        return wire.hasContent ? (wire.featuredArtists ?? []).map(\.name) : []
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
            try await api.client.postV1DiscoveryEvents(.init(body: .json(body))).noContent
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
