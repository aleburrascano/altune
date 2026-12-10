import AltuneShared
import Foundation

public enum PlayerPhase: Equatable, Sendable {
    case idle
    case loading
    case playing
    case paused
    case ended
    case failed
}

public enum PlayFailure: Equatable, Sendable {
    /// The engine cannot play this audio.
    case unplayable
    /// The audio could not be fetched.
    case request(RequestFailure)

    public var message: String {
        switch self {
        case .unplayable:
            return "This track can't be played."
        case .request(let failure):
            return failure.message(whileTrying: "play this track")
        }
    }
}

/// Everything a player screen draws, as one value.
public struct PlayerSnapshot: Equatable, Sendable {
    public var current: QueueTrack?
    public var phase: PlayerPhase
    public var positionMs: Int
    public var durationMs: Int
    public var queue: [QueueTrack]
    public var currentIndex: Int
    public var repeatMode: RepeatMode
    public var shuffled: Bool
    public var failure: PlayFailure?
    public var rate: Double
    public var volume: Double
    public var sleepMinutesLeft: Int?

    public static let idle = PlayerSnapshot(
        current: nil, phase: .idle, positionMs: 0, durationMs: 0, queue: [], currentIndex: -1,
        repeatMode: .off, shuffled: false, failure: nil, rate: PlaybackRate.normal,
        volume: PlaybackVolume.full, sleepMinutesLeft: nil)

    public var isActive: Bool {
        phase == .playing || phase == .loading
    }
}

/// What the lock screen and Control Center show, as one value. Nil when nothing is queued.
public struct NowPlayingSnapshot: Equatable, Sendable {
    public let title: String
    public let artist: String
    public let artworkURL: URL?
    public let durationMs: Int
    public let elapsedMs: Int
    public let isPlaying: Bool
    /// The speed the position advances at: the chosen speed while playing, 0 otherwise.
    public let playbackRate: Double

    public init(
        title: String,
        artist: String,
        artworkURL: URL?,
        durationMs: Int,
        elapsedMs: Int,
        isPlaying: Bool,
        playbackRate: Double
    ) {
        self.title = title
        self.artist = artist
        self.artworkURL = artworkURL
        self.durationMs = durationMs
        self.elapsedMs = elapsedMs
        self.isPlaying = isPlaying
        self.playbackRate = playbackRate
    }

    public init?(_ snapshot: PlayerSnapshot) {
        guard let track = snapshot.current else { return nil }
        let playing = snapshot.phase == .playing
        self.init(
            title: track.title,
            artist: track.artist,
            artworkURL: track.artworkURL,
            durationMs: snapshot.durationMs,
            elapsedMs: snapshot.positionMs,
            isPlaying: playing,
            playbackRate: playing ? snapshot.rate : 0
        )
    }
}

/// The lock screen and headphone buttons. Each one is a queue or transport operation.
public enum RemoteCommand: Equatable, Sendable {
    case play
    case pause
    case togglePlayPause
    case next
    case previous
    case seek(positionMs: Int)
}
