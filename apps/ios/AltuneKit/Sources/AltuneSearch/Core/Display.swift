public enum Format {
    private static let secondsPerMinute = 60

    public static func duration(seconds: Int) -> String {
        let whole = max(0, seconds)
        let rest = whole % secondsPerMinute
        return "\(whole / secondsPerMinute):\(rest < 10 ? "0" : "")\(rest)"
    }

    public static func count(_ count: Int, noun: String) -> String {
        count == 1 ? "\(count) \(noun)" : "\(count) \(noun)s"
    }

    public static func featuring(_ artist: String, guests: [String]) -> String {
        guests.isEmpty ? artist : "\(artist) feat. \(guests.joined(separator: ", "))"
    }
}

extension HitKind {
    public var singularTitle: String {
        switch self {
        case .track:
            return "Track"
        case .album:
            return "Album"
        case .artist:
            return "Artist"
        case .other:
            return "Result"
        }
    }

    public var pluralTitle: String {
        switch self {
        case .track:
            return "Tracks"
        case .album:
            return "Albums"
        case .artist:
            return "Artists"
        case .other:
            return "More results"
        }
    }
}

extension SuggestionKind {
    public var label: String {
        switch self {
        case .artist:
            return "Artist"
        case .track:
            return "Track"
        case .album:
            return "Album"
        case .query, .other:
            return "Search"
        }
    }
}

extension Hit {
    public var line: String {
        line(guests: featuredArtists)
    }

    public func line(guests: [String]) -> String {
        line(guests: guests, year: year)
    }

    func line(guests: [String], year: Int?) -> String {
        var parts = [kind.singularTitle]
        if kind == .artist { return parts.joined(separator: " · ") }
        if let subtitle, !subtitle.isEmpty {
            parts.append(kind == .track ? Format.featuring(subtitle, guests: guests) : subtitle)
        }
        if kind == .album, let year { parts.append(String(year)) }
        return parts.joined(separator: " · ")
    }

    public var lineWithDuration: String {
        guard let durationSeconds else { return line }
        return "\(line) · \(Format.duration(seconds: durationSeconds))"
    }

    public func listID(at index: Int) -> String {
        let source = sources.first
        let identity = source?.externalID ?? "\(title)-\(index)"
        return "\(kind.rawValue)-\(source?.provider ?? "none")-\(identity)-\(index)"
    }
}
