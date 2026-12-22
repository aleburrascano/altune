package enum DurationText {
    private static let secondsPerMinute = 60

    package static func minutesAndSeconds(_ seconds: Int) -> String {
        let whole = max(0, seconds)
        let rest = whole % secondsPerMinute
        return "\(whole / secondsPerMinute):\(rest < 10 ? "0" : "")\(rest)"
    }
}
