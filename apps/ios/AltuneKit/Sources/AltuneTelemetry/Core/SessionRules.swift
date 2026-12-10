/// A telemetry session ends after half an hour without an event. Held to
/// `packages/test-cases/telemetry/events.json`.
public enum SessionRules {
    private static let inactivityMs = 1_800_000
    private static let suffixDigits = 8

    public static func rotates(lastActivityMs: Int, nowMs: Int) -> Bool {
        nowMs - lastActivityMs > inactivityMs
    }

    /// The moment in base 36, then up to eight base-36 digits of the fraction `random` (0 up to,
    /// not including, 1), as the web writes it. The server only needs a string.
    public static func makeID(nowMs: Int, random: Double) -> String {
        var fraction = min(max(random, 0), 1 - Double.ulpOfOne)
        var digits = ""
        while digits.count < suffixDigits && fraction > 0 {
            fraction *= 36
            let digit = Int(fraction)
            digits.append(String(digit, radix: 36))
            fraction -= Double(digit)
        }
        return "\(String(max(nowMs, 0), radix: 36))-\(digits)"
    }
}
