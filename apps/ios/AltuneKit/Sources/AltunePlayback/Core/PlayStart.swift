/// What made a track start: a tap on a track, the queue moving on, resuming, or a remote control.
public enum PlayTrigger: String, Equatable, Sendable {
    case play
    case queue
    case resume
    case remote
}

/// One value of the `play_start` payload.
public enum PlayStartValue: Equatable, Sendable {
    case number(Int)
    case flag(Bool)
    case text(String)
}

public typealias PlayStartPayload = [String: PlayStartValue]

/// The moments of one play start, all in milliseconds on the monotonic clock.
struct PlayMarks: Equatable {
    let requestedAtMs: Int
    let firstSinceLaunch: Bool
    let sinceLaunchMs: Int
    let sessionRenewing: Bool
    var urlsAtMs: Int?
    var readyAtMs: Int?
    var urlPrefetched = false
}

enum PlayStartRules {
    static let giveUpMs = 60_000
    static let progressWindowMs = 5_000
    private static let unknownRoute = "unknown"

    static func since(_ earlier: Int, _ later: Int) -> Int {
        max(0, later - earlier)
    }

    /// The fields every client sends for one play start. The names are the server's.
    static func payload(_ marks: PlayMarks, nowMs: Int) -> PlayStartPayload {
        var payload: PlayStartPayload = [
            "start_ms": .number(since(marks.requestedAtMs, nowMs)),
            "prefetched": .flag(marks.urlPrefetched),
            "local": .flag(false),
            "cache_hit": .flag(false),
            "url_prefetched": .flag(marks.urlPrefetched),
            "acquired": .flag(false),
            "first_play_since_launch": .flag(marks.firstSinceLaunch),
            "since_launch_ms": .number(marks.sinceLaunchMs),
            "session_restoring": .flag(marks.sessionRenewing),
            "setup_needed": .flag(false),
            "route": .text(unknownRoute),
        ]
        if let urlsAt = marks.urlsAtMs {
            payload["urls_ms"] = .number(since(marks.requestedAtMs, urlsAt))
        }
        if let readyAt = marks.readyAtMs {
            payload["ready_ms"] = .number(since(marks.requestedAtMs, readyAt))
        }
        return payload
    }
}
