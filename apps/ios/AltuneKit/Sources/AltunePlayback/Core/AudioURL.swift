import Foundation

/// A presigned storage url for one track, good until `expiresAt`.
public struct AudioURL: Equatable, Sendable {
    public let trackID: String
    public let url: URL
    public let expiresAt: Date
    /// The server's version of the audio file, when it said one. A pinned download records it.
    public let version: String?

    public init(trackID: String, url: URL, expiresAt: Date) {
        self.init(trackID: trackID, url: url, expiresAt: expiresAt, version: nil)
    }

    public init(trackID: String, url: URL, expiresAt: Date, version: String?) {
        self.trackID = trackID
        self.url = url
        self.expiresAt = expiresAt
        self.version = version
    }
}

public struct AudioURLBatch: Equatable, Sendable {
    public let urls: [AudioURL]
    /// The server's switch for early work: when false, nothing is fetched ahead of time.
    public let prefetchEnabled: Bool

    public init(urls: [AudioURL], prefetchEnabled: Bool) {
        self.urls = urls
        self.prefetchEnabled = prefetchEnabled
    }
}

enum AudioURLRules {
    /// A url is refreshed this long before it expires, so a track never starts on a dead one.
    static let refreshMargin: TimeInterval = 300

    static func isUsable(expiresAt: Date, now: Date) -> Bool {
        expiresAt.timeIntervalSince(now) > refreshMargin
    }

    /// How long until the soonest url needs a refresh; nil when there are none.
    static func refreshDelay(expiries: [Date], now: Date) -> TimeInterval? {
        guard let soonest = expiries.min() else { return nil }
        return max(soonest.timeIntervalSince(now) - refreshMargin, 0)
    }
}
