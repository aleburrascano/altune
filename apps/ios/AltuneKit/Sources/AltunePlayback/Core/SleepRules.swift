import AltuneStrings

public enum SleepRules {
    public static let minuteOptions = [15, 30, 45, 60]
    private static let msPerMinute = 60_000

    public static func endsAtMs(nowMs: Int, minutes: Int) -> Int {
        nowMs + minutes * msPerMinute
    }

    public static func minutesLeft(remainingMs: Int) -> Int {
        guard remainingMs > 0 else { return 0 }
        return (remainingMs + msPerMinute - 1) / msPerMinute
    }

    public static func hasElapsed(remainingMs: Int) -> Bool {
        remainingMs <= 0
    }

    public static func nextCheckMs(remainingMs: Int) -> Int {
        guard remainingMs > 0 else { return 0 }
        return (remainingMs - 1) % msPerMinute + 1
    }

    public static func subtitle(minutesLeft: Int?) -> String? {
        minutesLeft.map { Strings.Playback.Sleep.Pausing.status(minutes: $0) }
    }
}
