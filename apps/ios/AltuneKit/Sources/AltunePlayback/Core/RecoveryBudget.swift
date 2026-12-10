/// How often the app may ask the server to repair one track's audio. A track gets two quick
/// attempts; after that each attempt waits twice as long as the last (30 s, 60 s, ...) up to
/// the memory window, so a track that never plays cannot flood the server. A track forgotten
/// for the whole window starts fresh, and at most 64 tracks are remembered.
public struct RecoveryBudget: Equatable, Sendable {
    static let freeAttempts = 2
    static let cooldownBaseMs = 30_000
    static let memoryMs = 600_000
    static let growthFactor = 2
    static let maxTracked = 64

    private struct Run: Equatable, Sendable {
        var attempts: Int
        var lastAttemptMs: Int
    }

    private var runs: [String: Run] = [:]

    public init() {}

    /// True when the caller may ask the server now; the attempt is counted.
    public mutating func claim(trackID: String, nowMs: Int) -> Bool {
        forgetSettled(nowMs: nowMs)
        let run = runs[trackID]
        if let run, Self.isCoolingDown(run, nowMs: nowMs) { return false }
        if run == nil, runs.count >= Self.maxTracked { return false }
        runs[trackID] = Run(attempts: (run?.attempts ?? 0) + 1, lastAttemptMs: nowMs)
        return true
    }

    public mutating func reset() {
        runs.removeAll()
    }

    private mutating func forgetSettled(nowMs: Int) {
        runs = runs.filter { !Self.hasSettled($0.value, nowMs: nowMs) }
    }

    private static func hasSettled(_ run: Run, nowMs: Int) -> Bool {
        let elapsed = nowMs - run.lastAttemptMs
        return elapsed < 0 || elapsed >= memoryMs
    }

    private static func cooldownMs(attempts: Int) -> Int {
        guard attempts >= freeAttempts else { return 0 }
        var cooldown = cooldownBaseMs
        for _ in 0..<(attempts - freeAttempts) {
            cooldown = min(cooldown * growthFactor, memoryMs)
        }
        return min(cooldown, memoryMs)
    }

    private static func isCoolingDown(_ run: Run, nowMs: Int) -> Bool {
        nowMs - run.lastAttemptMs < cooldownMs(attempts: run.attempts)
    }
}
