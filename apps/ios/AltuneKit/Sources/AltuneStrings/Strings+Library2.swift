extension Strings.Library.Track.Retry {
    public static let action = "Retry download"
}

extension Strings.Library.Tracks {
    public enum NoMatch {}
    public static func count(count: Int) -> String {
        count == 1 ? "\(count) song" : "\(count) songs"
    }
    public static let empty = "No songs yet. Search for music and save it."
}

extension Strings.Library.Tracks.NoMatch {
    public static let empty = "No songs match."
}
