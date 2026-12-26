extension Strings.Search.Track.Featuring {
    public static func label(name: String) -> String {
        "Songs featuring \(name)"
    }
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

extension Strings.Search.Unreleased.Unavailable {
    public static let failed = "Unreleased songs aren't available right now. Try again in a moment."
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

extension Strings.Search.WrongAlbum {
    public enum Thanks {}
    public static let action = "Wrong album?"
    public static func failed(reason: String) -> String {
        "Couldn't send that. \(reason) Try again."
    }
}

extension Strings.Search.WrongAlbum.Thanks {
    public static let status = "Thanks, noted"
}
