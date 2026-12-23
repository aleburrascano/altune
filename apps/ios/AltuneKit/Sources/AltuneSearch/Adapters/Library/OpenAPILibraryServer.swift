import AltuneAPI
import AltuneShared

struct UnexpectedReply: Error {}

struct OpenAPILibraryServer: LibraryServer {
    let api: SearchAPI

    func addTrack(
        _ track: NewTrack,
        _ writing: Writing
    ) async throws(RequestFailure) -> SavedTrack {
        let input = Operations.PostV1Tracks.Input(body: .json(Self.body(track)))
        let wire = try await api.call {
            let output = try await api.client.postV1Tracks(input)
            switch output {
            case .created(let created):
                return try created.body.json
            case .ok(let found):
                return try found.body.json
            case .badRequest, .unauthorized, .contentTooLarge, .tooManyRequests,
                .internalServerError, .serviceUnavailable, .undocumented:
                throw UnexpectedReply()
            }
        }
        return SavedTrack(id: TrackID(wire.id), status: WireMapping.status(wire.acquisitionStatus))
    }

    func retryDownload(
        trackID: TrackID, _ writing: Writing
    ) async throws(RequestFailure) -> RetryOutcome {
        let input = Operations.PostV1TracksTrackIdRetry.Input(path: .init(trackId: trackID.value))
        do throws(RequestFailure) {
            _ = try await api.call { try await api.client.postV1TracksTrackIdRetry(input).accepted }
            return .started
        } catch .refused(.conflict) {
            return .notFailed
        } catch .refused(.notFound) {
            return .gone
        }
    }

    private static func body(_ track: NewTrack) -> Wire.CreateTrackRequest {
        Wire.CreateTrackRequest(
            album: track.album,
            artist: track.artist,
            artworkUrl: track.artworkURL?.absoluteString,
            durationSeconds: track.durationSeconds.map(Double.init),
            explicit: track.explicit,
            featuredArtists: track.featuredArtists.map { .init(name: $0) },
            genre: track.genre,
            isrc: track.isrc?.value,
            mbid: track.mbid?.value,
            sources: track.sources.map {
                .init(externalId: $0.externalID.value, provider: $0.provider.name)
            },
            title: track.title,
            trackNumber: track.trackNumber,
            year: track.year
        )
    }
}
