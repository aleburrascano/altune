import Foundation

/// The numbers that bound offline downloads. The values are the Expo app's (see
/// `Tests/AltuneOfflineTests/Cases/limits.json`, which the tests read), except the concurrency.
public struct OfflineLimits: Equatable, Sendable {
    /// Pinned audio on disk stops growing at this many bytes.
    public var maxPinnedBytes: Int64
    /// Nothing is pinned while the device has less than this free.
    public var minFreeBytes: Int64
    /// Downloads running at once.
    public var maxConcurrentDownloads: Int
    /// Tries per track, the first included.
    public var maxAttempts: Int
    public var retryBaseMs: Int
    /// One download that has not finished by then is given up.
    public var downloadTimeoutSeconds: Double

    public init(
        maxPinnedBytes: Int64 = 8_589_934_592,
        minFreeBytes: Int64 = 536_870_912,
        maxConcurrentDownloads: Int = 2,
        maxAttempts: Int = 3,
        retryBaseMs: Int = 2_000,
        downloadTimeoutSeconds: Double = 120
    ) {
        self.maxPinnedBytes = maxPinnedBytes
        self.minFreeBytes = minFreeBytes
        self.maxConcurrentDownloads = max(1, maxConcurrentDownloads)
        self.maxAttempts = max(1, maxAttempts)
        self.retryBaseMs = retryBaseMs
        self.downloadTimeoutSeconds = downloadTimeoutSeconds
    }

    public static let standard = OfflineLimits()
}

public enum StorageRules {
    /// Full when the pins reached the cap or the device is nearly out of space. A device that
    /// cannot say how much is free (`nil`) is not treated as full.
    public static func isFull(
        pinnedBytes: Int64, freeBytes: Int64?, limits: OfflineLimits
    ) -> Bool {
        if pinnedBytes >= limits.maxPinnedBytes { return true }
        guard let freeBytes else { return false }
        return freeBytes < limits.minFreeBytes
    }
}

public enum RetrySchedule {
    private static let maxExponent = 30

    /// How long to wait before retry number `retry` (1 is the first retry): half of
    /// `base * 2^(retry - 1)` plus a random share of the other half. `random` is in 0...1.
    public static func delayMs(retry: Int, random: Double, baseMs: Int) -> Int {
        let exponent = min(max(retry - 1, 0), maxExponent)
        let ceiling = Double(baseMs) * pow(2, Double(exponent))
        let half = ceiling / 2
        return Int((half + min(max(random, 0), 1) * half).rounded())
    }
}

public enum VersionRule {
    /// A kept file is stale when the server names a version and the file's differs.
    public static func isStale(kept: String?, expected: String?) -> Bool {
        guard let expected, !expected.isEmpty else { return false }
        return kept != expected
    }
}
