import AltuneStrings

package enum Format {
    private static let secondsPerMinute = 60

    public static func duration(seconds: Int) -> String {
        let whole = max(0, seconds)
        let rest = whole % secondsPerMinute
        return "\(whole / secondsPerMinute):\(rest < 10 ? "0" : "")\(rest)"
    }

    public static func featuring(_ artist: String, guests: [String]) -> String {
        guests.isEmpty
            ? artist : Strings.Search.Line.Featuring.title(artist: artist, guests: names(guests))
    }

    package static func line(_ parts: [String]) -> String {
        parts.dropFirst().reduce(parts.first ?? "") {
            Strings.Search.Line.Next.title(line: $0, next: $1)
        }
    }

    package static func names(_ names: [String]) -> String {
        names.dropFirst().reduce(names.first ?? "") {
            Strings.Search.Names.Next.title(names: $0, next: $1)
        }
    }
}
