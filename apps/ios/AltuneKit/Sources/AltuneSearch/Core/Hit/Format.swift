package enum Format {
    private static let secondsPerMinute = 60

    public static func duration(seconds: Int) -> String {
        let whole = max(0, seconds)
        let rest = whole % secondsPerMinute
        return "\(whole / secondsPerMinute):\(rest < 10 ? "0" : "")\(rest)"
    }

    public static func featuring(_ artist: String, guests: [String]) -> String {
        guests.isEmpty ? artist : "\(artist) feat. \(guests.joined(separator: ", "))"
    }
}
