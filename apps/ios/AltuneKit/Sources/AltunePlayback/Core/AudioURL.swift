import Foundation

public struct AudioURL: Equatable, Sendable {
    public let trackID: String
    public let url: URL
    public let expiresAt: Date
    public let version: String?

    public init(trackID: String, url: URL, expiresAt: Date, version: String? = nil) {
        self.trackID = trackID
        self.url = url
        self.expiresAt = expiresAt
        self.version = version
    }
}

public struct AudioURLBatch: Equatable, Sendable {
    public let urls: [AudioURL]
    public let prefetchEnabled: Bool

    public init(urls: [AudioURL], prefetchEnabled: Bool) {
        self.urls = urls
        self.prefetchEnabled = prefetchEnabled
    }
}

enum AudioURLRules {
    static let refreshMargin: TimeInterval = 300

    static func isUsable(expiresAt: Date, now: Date) -> Bool {
        expiresAt.timeIntervalSince(now) > refreshMargin
    }

    static func refreshDelay(expiries: [Date], now: Date) -> TimeInterval? {
        guard let soonest = expiries.min() else { return nil }
        return max(soonest.timeIntervalSince(now) - refreshMargin, 0)
    }
}
