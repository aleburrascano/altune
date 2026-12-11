extension Strings.Search.Recent.Clear {
    public static let action = "Clear history"
    public static let confirm = "Clear recent searches"
    public static func failed(reason: String) -> String {
        "Couldn't clear history. \(reason) Try again."
    }
}

extension Strings.Search.Recent.ClearDialog {
    public static let title = "Clear your recent searches?"
}

extension Strings.Search.Recent.Load {
    public static func failed(reason: String) -> String {
        "Couldn't load recent searches. \(reason) Try again."
    }
}

extension Strings.Search.Recent.Loading {
    public static let status = "Loading recent searches…"
}

extension Strings.Search.Recent.Start {
    public static let body = "Find songs, albums and artists to play or save."
    public static let title = "Search for music"
}

extension Strings.Search.Results {
    public enum Albums {}
    public enum Announcement {}
    public enum Artists {}
    public enum Corrected {}
    public enum Loading {}
    public enum More {}
    public enum NoMatch {}
    public enum None {}
    public enum Original {}
    public enum Partial {}
    public enum Search {}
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

extension Strings.Search.Results.Announcement {
    public static let failed = "Search failed"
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
    public static let failed = "Some results may be missing. A music source did not answer in time."
}

extension Strings.Search.Results.Search {
    public static func failed(reason: String) -> String {
        "Couldn't search. \(reason) Try again."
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
    public static func failed(reason: String) -> String {
        "Couldn't save. \(reason) Try again."
    }
}

extension Strings.Search.Save.Add {
    public static let action = "Save"
    public static func label(title: String) -> String {
        "Save \(title) to your library"
    }
}

extension Strings.Search.Save.Retry {
    public static let action = "Retry"
    public static func failed(reason: String) -> String {
        "Couldn't retry. \(reason) Try again."
    }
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
    public static func failed(name: String, reason: String) -> String {
        "Couldn't search for \(name). \(reason) Try again."
    }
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
    public enum Unavailable {}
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
    public static func failed(reason: String) -> String {
        "Couldn't load unreleased songs. \(reason) Try again."
    }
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
