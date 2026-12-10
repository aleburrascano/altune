/// The sleep timer's lengths and clock rules (`extras/sleep-timer.json`).
public enum SleepRules {
    public static let minuteOptions = [15, 30, 45, 60]
    private static let msPerMinute = 60_000

    public static func endsAtMs(nowMs: Int, minutes: Int) -> Int {
        nowMs + minutes * msPerMinute
    }

    /// A partial minute counts as a whole one, and never below 0.
    public static func minutesLeft(remainingMs: Int) -> Int {
        guard remainingMs > 0 else { return 0 }
        return (remainingMs + msPerMinute - 1) / msPerMinute
    }

    public static func hasElapsed(remainingMs: Int) -> Bool {
        remainingMs <= 0
    }

    /// How long until the minutes left next change, or until the end when that is sooner.
    public static func nextCheckMs(remainingMs: Int) -> Int {
        guard remainingMs > 0 else { return 0 }
        return (remainingMs - 1) % msPerMinute + 1
    }

    public static func subtitle(minutesLeft: Int?) -> String? {
        minutesLeft.map { "Pausing in \($0) min" }
    }
}
