import Foundation

public enum StreamState: Equatable, Sendable {
    case connecting
    case live
    case down
}

/// When the event stream asks again after it ends, and how long it waits in silence. Web's
/// `core/stream.ts` is the same arithmetic, held to it by `download/stream.json`.
public enum StreamTiming {
    /// No bytes at all (the server sends heartbeats) for this long means the connection is dead.
    public static let silenceLimitMilliseconds = 60_000

    private static let baseMilliseconds = 1_000.0
    private static let maxMilliseconds = 30_000.0
    private static let backoffFactor = 2.0
    private static let jitterShare = 0.25
    private static let maxRetryAfterMilliseconds = 300_000.0
    private static let millisecondsPerSecond = 1_000.0

    /// Exponential backoff from one second to thirty, plus up to a quarter more by `random`
    /// (0 to 1), and never less than the server's own minimum.
    public static func reconnectDelayMilliseconds(
        attempt: Int, minimumMilliseconds: Double, random: Double
    ) -> Double {
        let base = min(baseMilliseconds * pow(backoffFactor, Double(attempt)), maxMilliseconds)
        return max(base + base * jitterShare * random, minimumMilliseconds)
    }

    /// The wait a `Retry-After` header asks for, as seconds or an HTTP date, at most five
    /// minutes; nothing when it is absent or unreadable.
    public static func retryAfterMilliseconds(header: String?, now: Date) -> Double {
        guard let header else { return 0 }
        let text = header.trimmingCharacters(in: .whitespaces)
        let wait: Double
        if !text.isEmpty, text.allSatisfy({ $0 >= "0" && $0 <= "9" }), let seconds = Double(text) {
            wait = seconds * millisecondsPerSecond
        } else if let date = httpDate(text) {
            wait = date.timeIntervalSince(now) * millisecondsPerSecond
        } else {
            return 0
        }
        return min(max(wait, 0), maxRetryAfterMilliseconds)
    }

    private static func httpDate(_ text: String) -> Date? {
        let formatter = DateFormatter()
        formatter.locale = Locale(identifier: "en_US_POSIX")
        formatter.timeZone = TimeZone(identifier: "GMT")
        formatter.dateFormat = "EEE, dd MMM yyyy HH:mm:ss zzz"
        return formatter.date(from: text)
    }
}
