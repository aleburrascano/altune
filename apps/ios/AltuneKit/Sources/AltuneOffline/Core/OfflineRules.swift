import Foundation

public struct OfflineLimits: Equatable, Sendable {
    public var maxPinnedBytes: Int64
    public var minFreeBytes: Int64
    public var maxConcurrentDownloads: Int
    public var maxAttempts: Int
    public var retryBaseMs: Int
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

    public static func delayMs(retry: Int, random: Double, baseMs: Int) -> Int {
        let exponent = min(max(retry - 1, 0), maxExponent)
        let ceiling = Double(baseMs) * pow(2, Double(exponent))
        let half = ceiling / 2
        return Int((half + min(max(random, 0), 1) * half).rounded())
    }
}

public enum VersionRule {
    public static func isStale(kept: String?, expected: String?) -> Bool {
        guard let expected, !expected.isEmpty else { return false }
        return kept != expected
    }
}
