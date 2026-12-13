import AltuneAPI
import AltuneShared

struct OpenAPILibraryServer: LibraryContentServer {
    let api: LibraryAPI

    func tracks(
        in scope: TrackScope,
        _ request: PageRequest
    ) async throws(RequestFailure) -> TrackPage {
        var query = Operations.GetV1Tracks.Input.Query(
            limit: request.limit,
            offset: request.offset > 0 ? request.offset : nil,
            q: request.query.isEmpty ? nil : request.query,
            sort: request.sort?.rawValue
        )
        switch scope {
        case .all:
            break
        case .album(let identityKey):
            query.albumKey = identityKey
        case .artist(let identityKey):
            query.artistKey = identityKey
        }
        let input = Operations.GetV1Tracks.Input(query: query)
        let wire = try await api.call { try await api.client.getV1Tracks(input).ok.body.json }
        return WireMapping.trackPage(wire)
    }

    func albums(_ request: PageRequest) async throws(RequestFailure) -> GroupPage<AlbumGroup> {
        let input = Operations.GetV1LibraryAlbums.Input(
            query: .init(
                limit: request.limit,
                offset: request.offset > 0 ? request.offset : nil,
                q: request.query.isEmpty ? nil : request.query,
                sort: request.sort?.rawValue
            )
        )
        let wire = try await api.call {
            try await api.client.getV1LibraryAlbums(input).ok.body.json
        }
        return GroupPage(items: wire.items.map(WireMapping.album), total: wire.total)
    }

    func artists(_ request: PageRequest) async throws(RequestFailure) -> GroupPage<ArtistGroup> {
        let input = Operations.GetV1LibraryArtists.Input(
            query: .init(
                limit: request.limit,
                offset: request.offset > 0 ? request.offset : nil,
                q: request.query.isEmpty ? nil : request.query,
                sort: request.sort?.rawValue
            )
        )
        let wire = try await api.call {
            try await api.client.getV1LibraryArtists(input).ok.body.json
        }
        return GroupPage(items: wire.items.map(WireMapping.artist), total: wire.total)
    }

    func featuring(_ artist: FeaturedArtist) async throws(RequestFailure) -> FeaturingList {
        let input = Operations.GetV1TracksFeaturing.Input(
            query: .init(
                deezerId: artist.deezerID,
                mbid: artist.mbid,
                name: artist.name.isEmpty ? nil : artist.name
            )
        )
        let wire = try await api.call {
            try await api.client.getV1TracksFeaturing(input).ok.body.json
        }
        return FeaturingList(items: wire.items.map(WireMapping.track), total: wire.total)
    }

    func facts(trackID: String) async throws(RequestFailure) -> TrackFacts? {
        let input = Operations.GetV1TracksTrackIdStatus.Input(path: .init(trackId: trackID))
        let wire = try await api.call {
            try await api.client.getV1TracksTrackIdStatus(input).ok.body.json
        }
        return wire.serverFacts.map(WireMapping.facts)
    }

    func deleteTrack(id: String) async throws(RequestFailure) {
        let input = Operations.DeleteV1TracksTrackId.Input(path: .init(trackId: id))
        _ = try await api.call { try await api.client.deleteV1TracksTrackId(input).noContent }
    }

    func retryDownload(trackID: String) async throws(RequestFailure) {
        let input = Operations.PostV1TracksTrackIdRetry.Input(path: .init(trackId: trackID))
        _ = try await api.call { try await api.client.postV1TracksTrackIdRetry(input).accepted }
    }

    func reacquire(trackID: String) async throws(RequestFailure) {
        let input = Operations.PostV1TracksTrackIdReacquire.Input(path: .init(trackId: trackID))
        _ = try await api.call { try await api.client.postV1TracksTrackIdReacquire(input).accepted }
    }

    func setTrackNumber(id: String, to number: Int) async throws(RequestFailure) {
        let input = Operations.PatchV1TracksTrackIdTrackNumber.Input(
            path: .init(trackId: id),
            body: .json(.init(trackNumber: number))
        )
        _ = try await api.call {
            try await api.client.patchV1TracksTrackIdTrackNumber(input).noContent
        }
    }
}

struct OpenAPIMaintenanceServer: MaintenanceServer {
    let api: LibraryAPI

    func backfillFeatured(offset: Int) async throws(RequestFailure) -> BackfillPage {
        let input = Operations.PostV1TracksFeaturedBackfill.Input(
            query: .init(offset: offset > 0 ? offset : nil)
        )
        let wire = try await api.call {
            try await api.client.postV1TracksFeaturedBackfill(input).ok.body.json
        }
        return BackfillPage(
            scanned: wire.scanned,
            updated: wire.updated,
            truncated: wire.truncated,
            nextOffset: wire.nextOffset
        )
    }

    func clearSearchHistory() async throws(RequestFailure) {
        _ = try await api.call {
            try await api.client.deleteV1DiscoverySearchHistory(.init()).noContent
        }
    }
}
