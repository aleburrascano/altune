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
    public enum Line {}
    public enum List {}
    public enum Load {}
    public enum Names {}
    public enum Owned {}
    public enum Ownership {}
    public enum Query {}
    public enum Recent {}
    public enum Refresh {}
    public enum Results {}
    public enum Save {}
    public enum SeeAll {}
    public enum TopMatch {}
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
    public static func failed(saved: Int, failed: Int) -> String {
        "Saved \(saved), but \(failed) could not be saved. Try again."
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
    public enum AppearsOn {}
    public enum Compilations {}
    public enum Eps {}
    public enum Live {}
    public enum Releases {}
    public enum Similar {}
    public enum SingleReleases {}
    public enum TopTracks {}
}

extension Strings.Search.Artist.Albums {
    public static let empty = "No albums found."
}

extension Strings.Search.Artist.AppearsOn {
    public static let title = "Appears on"
}

extension Strings.Search.Artist.Compilations {
    public static let title = "Compilations"
}

extension Strings.Search.Artist.Eps {
    public static let title = "EPs"
}

extension Strings.Search.Artist.Live {
    public static let title = "Live"
}

extension Strings.Search.Artist.Releases {
    public static let title = "Albums"
}

extension Strings.Search.Artist.Similar {
    public static let title = "Fans also like"
}

extension Strings.Search.Artist.SingleReleases {
    public static let title = "Singles"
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
    public enum NotInResults {}
}

extension Strings.Search.Detail.Missing {
    public static let title = "We couldn't find that"
}

extension Strings.Search.Detail.NotInResults {
    public static let failed = "It is no longer in the results. Go back and search for it again."
}

extension Strings.Search.Discover {
    public static let title = "Discover"
}

extension Strings.Search.Fact {
    public enum Album {}
    public enum Length {}
    public enum Year {}
}

extension Strings.Search.Fact.Album {
    public static let title = "Album"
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
    public enum Full {}
    public enum Item {}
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

extension Strings.Search.Favorite.Full {
    public static let failed = "Your favourites are full. Remove one to add another."
}

extension Strings.Search.Favorite.Item {
    public static func failed(title: String, reason: String) -> String {
        "Couldn't favourite \(title). \(reason) Try again."
    }
}

extension Strings.Search.Favorite.Remove {
    public static func failed(title: String, reason: String) -> String {
        "Couldn't remove \(title) from favourites. \(reason) Try again."
    }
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
    public enum Playlist {}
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

extension Strings.Search.Kind.Playlist {
    public static let title = "Playlist"
}

extension Strings.Search.Kind.Track {
    public static let title = "Song"
}

extension Strings.Search.Library {
    public enum Failed {}
    public static func count(count: Int) -> String {
        count == 1 ? "\(count) song in your library" : "\(count) songs in your library"
    }
    public static let empty = "Nothing from here is in your library yet."
    public static let title = "In your library"
}

extension Strings.Search.Library.Failed {
    public static let status = "Download failed. Retry it in your library."
}

extension Strings.Search.Line {
    public enum Featuring {}
    public enum Next {}
}

extension Strings.Search.Line.Featuring {
    public static func title(artist: String, guests: String) -> String {
        "\(artist) feat. \(guests)"
    }
}

extension Strings.Search.Line.Next {
    public static func title(line: String, next: String) -> String {
        "\(line) · \(next)"
    }
}

extension Strings.Search.List {
    public enum Partial {}
    public enum Pending {}
    public enum Source {}
}

extension Strings.Search.List.Partial {
    public static let status = "Some items may be missing."
}

extension Strings.Search.List.Pending {
    public static let status = "Still loading, check back in a moment."
}

extension Strings.Search.List.Source {
    public static let failed = "Couldn't load this from its source right now. Try again."
}

extension Strings.Search.Load {
    public static func failed(reason: String) -> String {
        "Couldn't load. \(reason) Try again."
    }
}
