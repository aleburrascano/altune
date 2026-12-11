import AltuneStrings
import Foundation

public enum PlaybackDisplay {
    private static let msPerSecond = 1_000
    private static let secondsPerMinute = 60
    private static let noTime = "0:00"

    public static func clock(ms milliseconds: Int) -> String {
        let total = max(0, milliseconds) / msPerSecond
        let seconds = total % secondsPerMinute
        return "\(total / secondsPerMinute):\(seconds < 10 ? "0" : "")\(seconds)"
    }

    public static func remaining(positionMs: Int, durationMs: Int) -> String {
        guard durationMs > 0 else { return "" }
        return "-\(clock(ms: max(0, durationMs - positionMs)))"
    }

    public static func length(seconds: Double?) -> String {
        guard let seconds, seconds >= 1 else { return "" }
        return clock(ms: Int(seconds * Double(msPerSecond)))
    }

    public static func positionDescription(positionMs: Int, durationMs: Int) -> String {
        let elapsed = positionMs > 0 ? clock(ms: positionMs) : noTime
        guard durationMs > 0 else { return elapsed }
        return Strings.Playback.Scrubber.Progress.label(
            position: elapsed, duration: clock(ms: durationMs))
    }

    public static func progress(positionMs: Int, durationMs: Int) -> Double {
        guard durationMs > 0 else { return 0 }
        return min(1, max(0, Double(positionMs) / Double(durationMs)))
    }
}

extension QueueTrack {
    public var isPreview: Bool {
        trackID == nil
    }
}

extension PlayFailure {
    public var canRetry: Bool {
        if case .request = self { return true }
        return false
    }
}

extension RemoteCommand {
    public static func seek(seconds: Double) -> RemoteCommand {
        let target = seconds.isFinite ? Int((max(0, seconds) * 1_000).rounded()) : 0
        return .seek(positionMs: target)
    }
}

extension NowPlayingSnapshot {
    private static let elapsedDriftMs = 5_000

    public func needsRefresh(after previous: NowPlayingSnapshot?) -> Bool {
        guard let previous else { return true }
        if title != previous.title || artist != previous.artist { return true }
        if artworkURL != previous.artworkURL || durationMs != previous.durationMs { return true }
        if isPlaying != previous.isPlaying || playbackRate != previous.playbackRate { return true }
        return abs(elapsedMs - previous.elapsedMs) >= Self.elapsedDriftMs
    }
}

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

    public static func classify(_ chain: [Cause]) -> EngineFailure {
        if chain.contains(where: { $0.domain == mediaDomain && undecodable.contains($0.code) }) {
            return .decode
        }
        if chain.contains(where: { $0.domain == urlDomain }) { return .network }
        return .unknown
    }
}
