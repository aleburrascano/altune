import Foundation

package enum StreamState: Equatable, Sendable {
    case connecting
    case live
    case down
}

package enum StreamTiming {
    package static let silenceLimitMilliseconds = 60_000

    private static let baseMilliseconds = 1_000.0
    private static let maxMilliseconds = 30_000.0
    private static let backoffFactor = 2.0
    private static let jitterShare = 0.25
    private static let maxRetryAfterMilliseconds = 300_000.0
    private static let millisecondsPerSecond = 1_000.0

    package static func reconnectDelayMilliseconds(
        attempt: Int, minimumMilliseconds: Double, random: Double
    ) -> Double {
        let backoffMilliseconds = min(
            baseMilliseconds * pow(backoffFactor, Double(attempt)), maxMilliseconds)
        return max(backoffMilliseconds * (1 + jitterShare * random), minimumMilliseconds)
    }

    package static func retryAfterMilliseconds(header: String?, now: Date) -> Double {
        guard let header else { return 0 }
        let text = header.trimmingCharacters(in: .whitespaces)
        let waitSeconds: Double
        if !text.isEmpty, text.allSatisfy({ $0 >= "0" && $0 <= "9" }), let seconds = Double(text) {
            waitSeconds = seconds
        } else if let date = httpDate(text) {
            waitSeconds = date.timeIntervalSince(now)
        } else {
            return 0
        }
        return min(max(waitSeconds * millisecondsPerSecond, 0), maxRetryAfterMilliseconds)
    }

    private static func httpDate(_ text: String) -> Date? {
        let formatter = DateFormatter()
        formatter.locale = Locale(identifier: "en_US_POSIX")
        formatter.timeZone = TimeZone(identifier: "GMT")
        formatter.dateFormat = "EEE, dd MMM yyyy HH:mm:ss zzz"
        return formatter.date(from: text)
    }
}
