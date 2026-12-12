extension Strings.Library.Track.Retry {
    public static let action = "Retry download"
}

extension Strings.Library.Track.RetryNamed {
    public static func failed(title: String, reason: String) -> String {
        "Couldn't retry \(title). \(reason) Try again."
    }
}

extension Strings.Library.Track.Working {
    public static func label(title: String) -> String {
        "Working on \(title)"
    }
}

extension Strings.Library.Tracks {
    public enum NoMatch {}
    public static func count(count: Int) -> String {
        count == 1 ? "\(count) song" : "\(count) songs"
    }
    public static let empty = "No songs yet. Search for music and save it."
    public static func failed(reason: String) -> String {
        "Couldn't load your songs. \(reason) Try again."
    }
}

extension Strings.Library.Tracks.NoMatch {
    public static let empty = "No songs match."
}
