import AltuneStrings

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

extension HitKind {
    package var singularTitle: String {
        switch self {
        case .track:
            return Strings.Search.Kind.Track.title
        case .album:
            return Strings.Search.Kind.Album.title
        case .artist:
            return Strings.Search.Kind.Artist.title
        case .playlist:
            return Strings.Search.Kind.Playlist.title
        case .other:
            return Strings.Search.Kind.Other.title
        }
    }

    public var pluralTitle: String {
        switch self {
        case .track:
            return Strings.Library.Chip.Tracks.title
        case .album:
            return Strings.Library.Chip.Albums.title
        case .artist:
            return Strings.Library.Chip.Artists.title
        case .playlist:
            return Strings.Library.Chip.Playlists.title
        case .other:
            return Strings.Search.Results.More.title
        }
    }

    public var seeAllLabel: String? {
        switch self {
        case .track:
            return Strings.Search.Results.Tracks.SeeAll.label
        case .album:
            return Strings.Search.Results.Albums.SeeAll.label
        case .artist:
            return Strings.Search.Results.Artists.SeeAll.label
        case .playlist, .other:
            return nil
        }
    }

    public var noneFoundText: String? {
        switch self {
        case .track:
            return Strings.Search.Results.Tracks.empty
        case .album:
            return Strings.Search.Results.Albums.empty
        case .artist:
            return Strings.Search.Results.Artists.empty
        case .playlist, .other:
            return nil
        }
    }
}

extension SuggestionKind {
    public var label: String {
        switch self {
        case .artist:
            return Strings.Search.Kind.Artist.title
        case .track:
            return Strings.Search.Kind.Track.title
        case .album:
            return Strings.Search.Kind.Album.title
        case .query, .other:
            return Strings.Search.Suggestion.Query.title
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

    package var lineWithDuration: String {
        guard let durationSeconds else { return line }
        return "\(line) · \(Format.duration(seconds: durationSeconds))"
    }

    package func listID(at index: Int) -> String {
        let source = sources.first
        let identity = source?.externalID ?? "\(title)-\(index)"
        return "\(kind.rawValue)-\(source?.provider ?? "none")-\(identity)-\(index)"
    }
}
