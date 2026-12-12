import AltuneShared

public protocol AudioURLServer: Sendable {
    func resolve(_ trackIDs: [String]) async throws(RequestFailure) -> AudioURLBatch
}

public struct LibraryTracks: Equatable, Sendable {
    public let tracks: [QueueTrack]
    public let truncated: Bool

    public init(tracks: [QueueTrack], truncated: Bool) {
        self.tracks = tracks
        self.truncated = truncated
    }
}

public protocol QueueStateServer: Sendable {
    func load() async throws(RequestFailure) -> SavedQueue?
    func save(_ queue: QueueToSave) async throws(RequestFailure)
    func savePosition(_ position: QueuePosition) async throws(RequestFailure)
    func libraryTracks() async throws(RequestFailure) -> LibraryTracks
}

public protocol LyricsServer: Sendable {
    func lyrics(for request: LyricsRequest) async throws(RequestFailure) -> Lyrics
}

public protocol AudioRecoveryServer: Sendable {
    func recover(trackID: String) async throws(RequestFailure)
}

public protocol PlayStartSink: Sendable {
    func record(_ payload: PlayStartPayload) async
}
