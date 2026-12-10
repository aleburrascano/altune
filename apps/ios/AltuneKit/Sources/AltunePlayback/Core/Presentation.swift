import Foundation

/// How the player screens word times and tell tracks apart, as plain functions.
public enum PlaybackDisplay {
    private static let msPerSecond = 1_000
    private static let secondsPerMinute = 60
    private static let noTime = "0:00"

    /// `1:05`, from milliseconds. Nothing below zero is shown.
    public static func clock(ms milliseconds: Int) -> String {
        let total = max(0, milliseconds) / msPerSecond
        let seconds = total % secondsPerMinute
        return "\(total / secondsPerMinute):\(seconds < 10 ? "0" : "")\(seconds)"
    }

    /// The time left, `-2:12`, and empty while the length is not known.
    public static func remaining(positionMs: Int, durationMs: Int) -> String {
        guard durationMs > 0 else { return "" }
        return "-\(clock(ms: max(0, durationMs - positionMs)))"
    }

    /// The length of a queued track, `3:35`, and empty when it is not known.
    public static func length(seconds: Double?) -> String {
        guard let seconds, seconds >= 1 else { return "" }
        return clock(ms: Int(seconds * Double(msPerSecond)))
    }

    /// What VoiceOver reads for the position.
    public static func positionDescription(positionMs: Int, durationMs: Int) -> String {
        let elapsed = positionMs > 0 ? clock(ms: positionMs) : noTime
        return durationMs > 0 ? "\(elapsed) of \(clock(ms: durationMs))" : elapsed
    }

    /// Where the position sits in the track, from 0 to 1.
    public static func progress(positionMs: Int, durationMs: Int) -> Double {
        guard durationMs > 0 else { return 0 }
        return min(1, max(0, Double(positionMs) / Double(durationMs)))
    }
}

extension QueueTrack {
    /// A preview has no library id; its artist line already says "Preview".
    public var isPreview: Bool {
        trackID == nil
    }
}

extension PlayFailure {
    /// A fetch that failed can be tried again; a track the engine cannot decode cannot.
    public var canRetry: Bool {
        if case .request = self { return true }
        return false
    }
}

extension RemoteCommand {
    /// The lock screen's scrubber, in seconds, as a seek.
    public static func seek(seconds: Double) -> RemoteCommand {
        let target = seconds.isFinite ? Int((max(0, seconds) * 1_000).rounded()) : 0
        return .seek(positionMs: target)
    }
}

extension NowPlayingSnapshot {
    private static let elapsedDriftMs = 5_000

    /// Whether the lock screen needs the new snapshot. The system moves the position on by
    /// itself at the playback rate, so a plain tick of the position is not sent, only a jump
    /// of five seconds or more, and every change of what is shown or of playing and rate.
    public func needsRefresh(after previous: NowPlayingSnapshot?) -> Bool {
        guard let previous else { return true }
        if title != previous.title || artist != previous.artist { return true }
        if artworkURL != previous.artworkURL || durationMs != previous.durationMs { return true }
        if isPlaying != previous.isPlaying || playbackRate != previous.playbackRate { return true }
        return abs(elapsedMs - previous.elapsedMs) >= Self.elapsedDriftMs
    }
}

/// Which `EngineFailure` an error from the audio engine is, read from its domain and code, and
/// the same of the errors it wraps.
public enum EngineFailureRules {
    public struct Cause: Equatable, Sendable {
        public let domain: String
        public let code: Int

        public init(domain: String, code: Int) {
            self.domain = domain
            self.code = code
        }
    }

    private static let urlDomain = "NSURLErrorDomain"
    private static let mediaDomain = "AVFoundationErrorDomain"
    private static let undecodable: Set<Int> = [-11821, -11828]

    /// `chain` is the error first, then each error it wraps.
    public static func classify(_ chain: [Cause]) -> EngineFailure {
        if chain.contains(where: { $0.domain == mediaDomain && undecodable.contains($0.code) }) {
            return .decode
        }
        if chain.contains(where: { $0.domain == urlDomain }) { return .network }
        return .unknown
    }
}
