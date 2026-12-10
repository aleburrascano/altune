import AltunePlayback
import AltuneShared
import AltuneTestSupport
import Foundation

public typealias Reply<Input: Sendable, Output: Sendable> =
    @Sendable (Input) async -> Result<Output, RequestFailure>

public actor FakeAudioURLServer: AudioURLServer {
    public let log = CallLog<[String]>()

    private let expiresAt: Date
    private var reply: Reply<[String], AudioURLBatch>

    /// Answers every request with an `https://audio.altune.test/<id>.m4a` url that expires at
    /// `expiresAt`, until a test sets its own answer.
    public init(expiresAt: Date) {
        self.expiresAt = expiresAt
        reply = { ids in
            .success(
                AudioURLBatch(
                    urls: ids.map { Self.url(for: $0, expiresAt: expiresAt) }, prefetchEnabled: true
                ))
        }
    }

    public static func url(for trackID: String, expiresAt: Date) -> AudioURL {
        let link = URL(string: "https://audio.altune.test/\(trackID).m4a")
        return AudioURL(
            trackID: trackID, url: link ?? URL(fileURLWithPath: "/"), expiresAt: expiresAt)
    }

    public func onResolve(_ reply: @escaping Reply<[String], AudioURLBatch>) {
        self.reply = reply
    }

    public func resolve(_ trackIDs: [String]) async throws(RequestFailure) -> AudioURLBatch {
        await log.record(trackIDs)
        return try await reply(trackIDs).get()
    }
}

public actor FakeQueueStateServer: QueueStateServer {
    public enum Call: Equatable, Sendable {
        case load
        case save(QueueToSave)
        case libraryTracks
    }

    public let log = CallLog<Call>()

    private var loadReply: @Sendable () async -> Result<SavedQueue?, RequestFailure> = {
        .success(nil)
    }
    private var saveReply: Reply<QueueToSave, Void> = { _ in .success(()) }
    private var libraryReply: @Sendable () async -> Result<LibraryTracks, RequestFailure> = {
        .success(LibraryTracks(tracks: [], truncated: false))
    }

    public init() {}

    public typealias LoadReply = @Sendable () async -> Result<SavedQueue?, RequestFailure>

    public func onLoad(_ reply: @escaping LoadReply) {
        loadReply = reply
    }

    public func onSave(_ reply: @escaping Reply<QueueToSave, Void>) {
        saveReply = reply
    }

    public func onLibraryTracks(
        _ reply: @escaping @Sendable () async -> Result<LibraryTracks, RequestFailure>
    ) {
        libraryReply = reply
    }

    public func load() async throws(RequestFailure) -> SavedQueue? {
        await log.record(.load)
        return try await loadReply().get()
    }

    public func save(_ queue: QueueToSave) async throws(RequestFailure) {
        await log.record(.save(queue))
        try await saveReply(queue).get()
    }

    public func libraryTracks() async throws(RequestFailure) -> LibraryTracks {
        await log.record(.libraryTracks)
        return try await libraryReply().get()
    }
}

public actor FakeLyricsServer: LyricsServer {
    public let log = CallLog<LyricsRequest>()

    private var reply: Reply<LyricsRequest, Lyrics> = { _ in .failure(.offline) }

    public init() {}

    public func onLyrics(_ reply: @escaping Reply<LyricsRequest, Lyrics>) {
        self.reply = reply
    }

    public func lyrics(for request: LyricsRequest) async throws(RequestFailure) -> Lyrics {
        await log.record(request)
        return try await reply(request).get()
    }
}

public actor FakeAudioRecoveryServer: AudioRecoveryServer {
    public let log = CallLog<String>()

    private var reply: Reply<String, Void> = { _ in .success(()) }

    public init() {}

    public func onRecover(_ reply: @escaping Reply<String, Void>) {
        self.reply = reply
    }

    public func recover(trackID: String) async throws(RequestFailure) {
        await log.record(trackID)
        try await reply(trackID).get()
    }
}

/// Keeps every play start it is given.
public actor RecordingPlayStartSink: PlayStartSink {
    public let log = CallLog<PlayStartPayload>()

    public init() {}

    public func record(_ payload: PlayStartPayload) async {
        await log.record(payload)
    }
}
