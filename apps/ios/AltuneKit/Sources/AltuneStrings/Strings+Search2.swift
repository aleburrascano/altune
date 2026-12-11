extension Strings.Search.Results {
    public enum Albums {}
    public enum Artists {}
    public enum Corrected {}
    public enum Loading {}
    public enum More {}
    public enum NoMatch {}
    public enum None {}
    public enum Original {}
    public enum Partial {}
    public enum Top {}
    public enum Tracks {}
    public static func count(count: Int) -> String {
        count == 1 ? "\(count) result" : "\(count) results"
    }
}

extension Strings.Search.Results.Albums {
    public enum SeeAll {}
    public static let empty = "No albums found."
}

extension Strings.Search.Results.Albums.SeeAll {
    public static let label = "See all albums"
}

extension Strings.Search.Results.Artists {
    public enum SeeAll {}
    public static let empty = "No artists found."
}

extension Strings.Search.Results.Artists.SeeAll {
    public static let label = "See all artists"
}

extension Strings.Search.Results.Corrected {
    public static func status(query: String) -> String {
        "Showing results for “\(query)”."
    }
}

extension Strings.Search.Results.Loading {
    public static let status = "Searching…"
}

extension Strings.Search.Results.More {
    public static let title = "More results"
}

extension Strings.Search.Results.NoMatch {
    public static func empty(query: String) -> String {
        "No matches for “\(query)”. Check the spelling or try fewer words."
    }
}

extension Strings.Search.Results.None {
    public static let status = "No matches"
}

extension Strings.Search.Results.Original {
    public static func action(query: String) -> String {
        "Search instead for “\(query)”"
    }
}

extension Strings.Search.Results.Partial {
    public static func count(count: Int) -> String {
        count == 1
            ? "\(count) result. Some results may be missing"
            : "\(count) results. Some results may be missing"
    }
}

extension Strings.Search.Results.Top {
    public static let title = "Top result"
}

extension Strings.Search.Results.Tracks {
    public enum SeeAll {}
    public static let empty = "No songs found."
}

extension Strings.Search.Results.Tracks.SeeAll {
    public static let label = "See all songs"
}

extension Strings.Search.Save {
    public enum Add {}
    public enum Retry {}
    public enum Saved {}
    public enum Saving {}
}

extension Strings.Search.Save.Add {
    public static let action = "Save"
    public static func label(title: String) -> String {
        "Save \(title) to your library"
    }
}

extension Strings.Search.Save.Retry {
    public static let action = "Retry"
    public static func label(title: String) -> String {
        "Retry saving \(title)"
    }
}

extension Strings.Search.Save.Saved {
    public static func label(title: String) -> String {
        "\(title) is in your library"
    }
    public static let status = "Saved"
}

extension Strings.Search.Save.Saving {
    public static func label(title: String) -> String {
        "\(title) is downloading"
    }
    public static let status = "Saving…"
}

extension Strings.Search.SeeAll {
    public static let action = "See all"
}

extension Strings.Search.Suggestion {
    public enum Query {}
}

extension Strings.Search.Suggestion.Query {
    public static let title = "Search"
}

extension Strings.Search.TopMatch {
    public enum NoMatch {}
}

extension Strings.Search.TopMatch.NoMatch {
    public static func empty(name: String) -> String {
        "Nothing found for \(name)."
    }
}

extension Strings.Search.Track {
    public enum Featuring {}
    public enum Related {}
}

extension Strings.Search.Track.Featuring {
    public static func label(name: String) -> String {
        "Songs featuring \(name)"
    }
}

extension Strings.Search.Track.Related {
    public static let empty = "No related songs found."
    public static let title = "Related songs"
}

extension Strings.Search.Unreleased {
    public enum Checking {}
    public enum GeniusLookup {}
    public enum List {}
    public enum Looking {}
    public enum NoRelease {}
    public enum OffStreaming {}
    public enum Open {}
    public enum OpenWeb {}
    public enum Retry {}
    public enum Save {}
    public enum Saved {}
    public enum Screen {}
    public enum Search {}
    public enum SeeAll {}
    public enum SeeAllCount {}
    public enum StillChecking {}
    public static let empty = "No unreleased songs found."
    public static let title = "Unreleased"
}

extension Strings.Search.Unreleased.Checking {
    public static let status = "Checking for unreleased songs…"
}

extension Strings.Search.Unreleased.GeniusLookup {
    public static let action = "Look it up on Genius"
    public static func label(title: String) -> String {
        "Look up \(title) on Genius"
    }
}

extension Strings.Search.Unreleased.List {
    public enum Finding {}
    public enum Loading {}
    public enum NoMatch {}
    public enum Slow {}
    public static let empty = "No playable songs for this artist."
}

extension Strings.Search.Unreleased.List.Finding {
    public static let status = "Still finding more…"
}

extension Strings.Search.Unreleased.List.Loading {
    public static let status = "Loading unreleased songs…"
}

extension Strings.Search.Unreleased.List.NoMatch {
    public static func empty(query: String) -> String {
        "No matches for “\(query)”."
    }
}

extension Strings.Search.Unreleased.List.Slow {
    public static let status = "This is taking longer than usual."
}

extension Strings.Search.Unreleased.Looking {
    public static let status = "Looking for unreleased songs…"
}

extension Strings.Search.Unreleased.NoRelease {
    public static let status = "Release date not known"
}

extension Strings.Search.Unreleased.OffStreaming {
    public static let status = "Not on streaming services"
}

extension Strings.Search.Unreleased.Open {
    public static func label(title: String, host: String) -> String {
        "Open \(title) on \(host)"
    }
}

extension Strings.Search.Unreleased.OpenWeb {
    public static func label(title: String) -> String {
        "Open \(title) on the web"
    }
}

extension Strings.Search.Unreleased.Retry {
    public static let action = "Try saving again"
    public static func label(title: String) -> String {
        "Try saving \(title) again"
    }
}

extension Strings.Search.Unreleased.Save {
    public static let action = "Save to library"
    public static func label(title: String) -> String {
        "Save \(title)"
    }
}

extension Strings.Search.Unreleased.Saved {
    public static let status = "Saved to your library"
}

extension Strings.Search.Unreleased.Screen {
    public static let title = "Not on streaming"
}

extension Strings.Search.Unreleased.Search {
    public static let title = "Search these songs"
}

extension Strings.Search.Unreleased.SeeAll {
    public static let label = "See all unreleased"
}

extension Strings.Search.Unreleased.SeeAllCount {
    public static func action(count: Int) -> String {
        "See all (\(count))"
    }
}

extension Strings.Search.Unreleased.StillChecking {
    public static let status = "Still checking for unreleased songs. Check back in a moment."
}

extension Strings.Search.Versions {
    public enum Close {}
    public enum Show {}
    public static func count(count: Int) -> String {
        count == 1 ? "\(count) version" : "\(count) versions"
    }
}

extension Strings.Search.Versions.Close {
    public static let action = "Close"
}

extension Strings.Search.Versions.Show {
    public static func label(count: Int, title: String) -> String {
        count == 1 ? "Show \(count) version of \(title)" : "Show \(count) versions of \(title)"
    }
}
