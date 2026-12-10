import AltuneShared

/// `POST /v1/audio-urls`: presigned urls for tracks, one hour each.
public protocol AudioURLServer: Sendable {
    func resolve(_ trackIDs: [String]) async throws(RequestFailure) -> AudioURLBatch
}

/// The library's playable tracks, for rebuilding a saved queue, and whether the list is cut off.
public struct LibraryTracks: Equatable, Sendable {
    public let tracks: [QueueTrack]
    public let truncated: Bool

    public init(tracks: [QueueTrack], truncated: Bool) {
        self.tracks = tracks
        self.truncated = truncated
    }
}

/// `/v1/playback/queue-state`, and the library pages the saved queue is rebuilt from.
public protocol QueueStateServer: Sendable {
    /// Nil when nothing is saved.
    func load() async throws(RequestFailure) -> SavedQueue?
    func save(_ queue: QueueToSave) async throws(RequestFailure)
    func libraryTracks() async throws(RequestFailure) -> LibraryTracks
}

/// `GET /v1/discovery/lyrics` with `kind=track`.
public protocol LyricsServer: Sendable {
    func lyrics(for request: LyricsRequest) async throws(RequestFailure) -> Lyrics
}

/// `POST /v1/tracks/{id}/audio/recover`: asks the server to repair a track's audio.
public protocol AudioRecoveryServer: Sendable {
    func recover(trackID: String) async throws(RequestFailure)
}

/// Where a finished play start goes: the `play_start` telemetry event. A failure to record it is
/// the sink's to swallow; playback never waits on it.
public protocol PlayStartSink: Sendable {
    func record(_ payload: PlayStartPayload) async
}
