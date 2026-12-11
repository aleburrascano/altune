extension Strings {
    public enum Search {}
}

extension Strings.Search {
    public enum Album {}
    public enum Artist {}
    public enum CheckAgain {}
    public enum Detail {}
    public enum Discover {}
    public enum Fact {}
    public enum Favorite {}
    public enum Filter {}
    public enum Hit {}
    public enum Kind {}
    public enum Library {}
    public enum List {}
    public enum LoadMore {}
    public enum Owned {}
    public enum Ownership {}
    public enum Query {}
    public enum Recent {}
    public enum Results {}
    public enum Save {}
    public enum SeeAll {}
    public enum Suggestion {}
    public enum TopMatch {}
    public enum Track {}
    public enum Unreleased {}
    public enum Versions {}
    public enum WrongAlbum {}
}

extension Strings.Search.Album {
    public enum PlayAll {}
    public enum SaveAll {}
    public enum SaveToPlay {}
    public enum Saved {}
    public enum Tracks {}
}

extension Strings.Search.Album.PlayAll {
    public static func action(count: Int) -> String {
        "Play \(count)"
    }
}

extension Strings.Search.Album.SaveAll {
    public static func action(count: Int) -> String {
        "Save \(count)"
    }
    public static func label(count: Int) -> String {
        count == 1 ? "Save \(count) song to your library" : "Save \(count) songs to your library"
    }
}

extension Strings.Search.Album.SaveToPlay {
    public static let body = "Save songs to your library to play them here."
}

extension Strings.Search.Album.Saved {
    public static func status(count: Int) -> String {
        "Saved \(count) to your library."
    }
}

extension Strings.Search.Album.Tracks {
    public static let empty = "No songs found for this album."
}

extension Strings.Search.Artist {
    public enum Albums {}
    public enum TopTracks {}
}

extension Strings.Search.Artist.Albums {
    public static let empty = "No albums found."
}

extension Strings.Search.Artist.TopTracks {
    public static let empty = "No top songs found."
    public static let title = "Top songs"
}

extension Strings.Search.CheckAgain {
    public static let action = "Check again"
}

extension Strings.Search.Detail {
    public enum Missing {}
}

extension Strings.Search.Detail.Missing {
    public static let title = "We couldn't find that"
}

extension Strings.Search.Discover {
    public static let title = "Discover"
}

extension Strings.Search.Fact {
    public enum Album {}
    public enum Genre {}
    public enum Length {}
    public enum Year {}
}

extension Strings.Search.Fact.Album {
    public static let title = "Album"
}

extension Strings.Search.Fact.Genre {
    public static let title = "Genre"
}

extension Strings.Search.Fact.Length {
    public static let title = "Length"
}

extension Strings.Search.Fact.Year {
    public static let title = "Year"
}

extension Strings.Search.Favorite {
    public enum Add {}
    public enum Added {}
    public enum Remove {}
}

extension Strings.Search.Favorite.Add {
    public static let action = "Favourite"
    public static func label(title: String) -> String {
        "Add \(title) to favourites"
    }
}

extension Strings.Search.Favorite.Added {
    public static let status = "Favourited"
}

extension Strings.Search.Favorite.Remove {
    public static func label(title: String) -> String {
        "Remove \(title) from favourites"
    }
}

extension Strings.Search.Filter {
    public enum All {}
}

extension Strings.Search.Filter.All {
    public static let title = "All"
}

extension Strings.Search.Hit {
    public enum Preview {}
}

extension Strings.Search.Hit.Preview {
    public static let action = "Preview"
    public static func label(title: String) -> String {
        "Play a preview of \(title)"
    }
}

extension Strings.Search.Kind {
    public enum Album {}
    public enum Artist {}
    public enum Other {}
    public enum Track {}
}

extension Strings.Search.Kind.Album {
    public static let title = "Album"
}

extension Strings.Search.Kind.Artist {
    public static let title = "Artist"
}

extension Strings.Search.Kind.Other {
    public static let title = "Result"
}

extension Strings.Search.Kind.Track {
    public static let title = "Song"
}

extension Strings.Search.Library {
    public static func count(count: Int) -> String {
        count == 1 ? "\(count) song in your library" : "\(count) songs in your library"
    }
    public static let empty = "Nothing from here is in your library yet."
    public static let title = "In your library"
}

extension Strings.Search.List {
    public enum Pending {}
}

extension Strings.Search.List.Pending {
    public static let status = "Still loading, check back in a moment."
}

extension Strings.Search.LoadMore {
    public enum Loading {}
    public enum Retry {}
}

extension Strings.Search.LoadMore.Loading {
    public static let status = "Loading more…"
}

extension Strings.Search.LoadMore.Retry {
    public static let action = "Try loading more again"
}

extension Strings.Search.Owned {
    public enum Count {}
    public enum Partial {}
}

extension Strings.Search.Owned.Count {
    public static func body(count: Int) -> String {
        "\(count) in your library"
    }
}

extension Strings.Search.Owned.Partial {
    public static func body(owned: Int, total: Int) -> String {
        "\(owned) of \(total) in your library"
    }
}

extension Strings.Search.Ownership {
    public enum Add {}
    public enum Ready {}
    public enum Saving {}
}

extension Strings.Search.Ownership.Add {
    public static let status = "Not in your library yet. Save it to download it."
}

extension Strings.Search.Ownership.Ready {
    public static let status = "In your library."
}

extension Strings.Search.Ownership.Saving {
    public static let status = "Downloading to your library…"
}

extension Strings.Search.Query {
    public static let placeholder = "Search songs, albums, artists"
}

extension Strings.Search.Recent {
    public enum Clear {}
    public enum Loading {}
    public static let title = "Recent searches"
}

extension Strings.Search.Recent.Clear {
    public static let action = "Clear history"
}

extension Strings.Search.Recent.Loading {
    public static let status = "Loading recent searches…"
}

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
