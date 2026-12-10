/// A telemetry session ends after half an hour without an event. Held to
/// `packages/test-cases/telemetry/events.json`.
public enum SessionRules {
    private static let inactivityMs = 1_800_000
    private static let suffixScale = 2_821_109_907_456.0  // 36^8

    public static func rotates(lastActivityMs: Int, nowMs: Int) -> Bool {
        nowMs - lastActivityMs > inactivityMs
    }

    /// The moment and eight base-36 digits of `random` (0 up to, not including, 1).
    public static func makeID(nowMs: Int, random: Double) -> String {
        let clamped = min(max(random, 0), 0.999_999_999)
        let suffix = String(Int(clamped * suffixScale), radix: 36)
        let padded = String(repeating: "0", count: max(0, 8 - suffix.count)) + suffix
        return "\(String(max(nowMs, 0), radix: 36))-\(padded)"
    }
}
