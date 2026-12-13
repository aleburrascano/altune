import AltuneAPI
import AltuneShared
import Foundation

struct OpenAPIQueueStateServer: QueueStateServer {
    static let libraryPageSize = 2_000
    static let maxLibraryPages = 5

    let api: PlaybackAPI
    let sourceTap: QueueSourceTap

    func load() async throws(RequestFailure) -> SavedQueue? {
        let input = Operations.GetV1PlaybackQueueState.Input()
        _ = await sourceTap.take()
        let wire = try await api.call {
            try await api.client.getV1PlaybackQueueState(input).ok.body.json
        }
        let source = await sourceTap.take()
        guard !wire.trackIds.isEmpty else { return nil }
        return SavedQueue(
            trackIDs: wire.trackIds,
            naturalOrder: wire.naturalOrder,
            currentIndex: wire.currentIndex,
            positionMs: wire.positionMs,
            shuffled: wire.shuffled,
            repeatMode: Self.repeatMode(wire.repeatMode),
            currentTrack: wire.currentTrack.flatMap(Self.queueTrack),
            source: source,
            currentTrackUnavailable: wire.currentTrackUnavailable ?? false
        )
    }

    func save(_ queue: QueueToSave) async throws(RequestFailure) {
        let body = Components.Schemas.SaveQueueRequest(
            currentIndex: queue.currentIndex,
            naturalOrder: queue.naturalOrder,
            positionMs: queue.positionMs,
            repeatMode: queue.repeatMode.rawValue,
            shuffled: queue.shuffled,
            trackIds: queue.trackIDs
        )
        let input = Operations.PutV1PlaybackQueueState.Input(body: .json(body))
        await sourceTap.willSave(queue.source)
        _ = try await api.call { try await api.client.putV1PlaybackQueueState(input).noContent }
    }

    func savePosition(_ position: QueuePosition) async throws(RequestFailure) {
        let body = Components.Schemas.SaveQueuePositionRequest(
            currentIndex: position.currentIndex,
            currentTrackId: position.trackID,
            positionMs: position.positionMs)
        let input = Operations.PutV1PlaybackQueueStatePosition.Input(body: .json(body))
        _ = try await api.call {
            try await api.client.putV1PlaybackQueueStatePosition(input).noContent
        }
    }

    func libraryTracks() async throws(RequestFailure) -> LibraryTracks {
        var tracks: [QueueTrack] = []
        for page in 0..<Self.maxLibraryPages {
            let input = Operations.GetV1Tracks.Input(
                query: .init(limit: Self.libraryPageSize, offset: page * Self.libraryPageSize))
            let wire = try await api.call { try await api.client.getV1Tracks(input).ok.body.json }
            tracks += wire.items.filter { $0.acquisitionStatus == .ready }.map(Self.queueTrack)
            if !wire.hasMore { return LibraryTracks(tracks: tracks, truncated: false) }
        }
        return LibraryTracks(tracks: tracks, truncated: true)
    }

    private static func repeatMode(_ wire: Components.Schemas.RepeatModeName) -> RepeatMode {
        switch wire {
        case .off: return .off
        case .all: return .all
        case .one: return .one
        }
    }

    private static func queueTrack(_ wire: Components.Schemas.TrackDTO) -> QueueTrack {
        .library(
            id: wire.id, title: wire.title, artist: wire.artist,
            artworkURL: WireURL.web(wire.artworkUrl), durationSeconds: wire.durationSeconds)
    }

    private static func queueTrack(_ wire: Components.Schemas.CurrentTrackResponse) -> QueueTrack? {
        guard wire.acquisitionStatus == .ready else { return nil }
        return .library(
            id: wire.id, title: wire.title, artist: wire.artist,
            artworkURL: WireURL.web(wire.artworkUrl), durationSeconds: wire.durationSeconds)
    }
}

enum WireURL {
    static func web(_ raw: String?) -> URL? {
        guard let raw, let url = URL(string: raw), let scheme = url.scheme?.lowercased(),
            scheme == "https" || scheme == "http", url.host?.isEmpty == false
        else { return nil }
        return url
    }
}
