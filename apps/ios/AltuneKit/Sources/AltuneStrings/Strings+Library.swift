extension Strings {
    public enum Library {}
}

extension Strings.Library {
    public enum AddToPlaylist {}
    public enum AddTracks {}
    public enum Album {}
    public enum Albums {}
    public enum Artist {}
    public enum Artists {}
    public enum Chip {}
    public enum Delete {}
    public enum FeaturedArtists {}
    public enum Featuring {}
    public enum LoadMore {}
    public enum Loading {}
    public enum Name {}
    public enum PlayAll {}
    public enum Playlist {}
    public enum Playlists {}
    public enum Queue {}
    public enum Screen {}
    public enum Search {}
    public enum SearchHistory {}
    public enum Select {}
    public enum Selection {}
    public enum Shuffle {}
    public enum Sort {}
    public enum Track {}
    public enum Tracks {}
}

extension Strings.Library.AddToPlaylist {
    public enum Added {}
    public enum AlreadyThere {}
    public enum Created {}
    public enum None {}
    public enum NotAdded {}
    public enum Skipped {}
    public static let action = "Add to playlist"
    public static let empty = "You have no playlists yet. Make one above."
    public static func failed(reason: String) -> String {
        "Couldn't add to the playlist. \(reason) Try again."
    }
    public static let title = "Add to playlist"
}

extension Strings.Library.AddToPlaylist.Added {
    public static func status(count: Int, name: String) -> String {
        count == 1 ? "Added to \(name)." : "Added \(count) songs to \(name)."
    }
}

extension Strings.Library.AddToPlaylist.AlreadyThere {
    public static func status(count: Int, name: String) -> String {
        count == 1 ? "Already in \(name)." : "All \(count) songs were already in \(name)."
    }
}

extension Strings.Library.AddToPlaylist.Created {
    public static func status(name: String) -> String {
        "Created \(name)."
    }
}

extension Strings.Library.AddToPlaylist.None {
    public static let failed = "Choose a song to add."
}

extension Strings.Library.AddToPlaylist.NotAdded {
    public static func failed(name: String) -> String {
        "Created \(name), but the songs could not be added. Add them from the playlist."
    }
}

extension Strings.Library.AddToPlaylist.Skipped {
    public static func status(count: Int) -> String {
        "\(count) already there."
    }
}

extension Strings.Library.AddTracks {
    public static func action(count: Int) -> String {
        count == 1 ? "Add \(count) song" : "Add \(count) songs"
    }
    public static func title(name: String) -> String {
        "Add songs to \(name)"
    }
}

extension Strings.Library.Album {
    public static let empty = "Nothing from this album is in your library."
}

extension Strings.Library.Albums {
    public enum NoMatch {}
    public static let empty = "No albums yet. Save an album to see it."
    public static func failed(reason: String) -> String {
        "Couldn't load your albums. \(reason) Try again."
    }
}

extension Strings.Library.Albums.NoMatch {
    public static let empty = "No albums match."
}

extension Strings.Library.Artist {
    public static let empty = "Nothing from this artist is in your library."
}

extension Strings.Library.Artists {
    public enum NoMatch {}
    public static let empty = "No artists yet. Save a song to see its artist."
    public static func failed(reason: String) -> String {
        "Couldn't load your artists. \(reason) Try again."
    }
}

extension Strings.Library.Artists.NoMatch {
    public static let empty = "No artists match."
}

extension Strings.Library.Chip {
    public enum Albums {}
    public enum Artists {}
    public enum Playlists {}
    public enum Tracks {}
}

extension Strings.Library.Chip.Albums {
    public static let title = "Albums"
}

extension Strings.Library.Chip.Artists {
    public static let title = "Artists"
}

extension Strings.Library.Chip.Playlists {
    public static let title = "Playlists"
}

extension Strings.Library.Chip.Tracks {
    public static let title = "Songs"
}

extension Strings.Library.Delete {
    public static let action = "Delete"
}

extension Strings.Library.FeaturedArtists {
    public enum Updated {}
}

extension Strings.Library.FeaturedArtists.Updated {
    public static func status(updated: Int, scanned: Int) -> String {
        "Updated \(updated) of \(scanned) songs."
    }
}

extension Strings.Library.Featuring {
    public enum Explore {}
    public enum Incomplete {}
    public enum Loading {}
    public enum Searching {}
    public enum ThisArtist {}
    public static func empty(name: String) -> String {
        "Nothing in your library featuring \(name) yet."
    }
    public static func failed(reason: String) -> String {
        "Couldn't load songs. \(reason) Try again."
    }
    public static let title = "Featuring"
}

extension Strings.Library.Featuring.Explore {
    public static func action(name: String) -> String {
        "Search for \(name)"
    }
}

extension Strings.Library.Featuring.Incomplete {
    public static let failed = "This link is incomplete, so there is no artist to show."
}

extension Strings.Library.Featuring.Loading {
    public static let status = "Loading songs…"
}

extension Strings.Library.Featuring.Searching {
    public static let status = "Searching…"
}

extension Strings.Library.Featuring.ThisArtist {
    public static let title = "this artist"
}

extension Strings.Library.LoadMore {
    public static let action = "Load more"
    public static func failed(reason: String) -> String {
        "Couldn't load more. \(reason) Try again."
    }
}

extension Strings.Library.Loading {
    public static let status = "Loading…"
}

extension Strings.Library.Name {
    public enum Create {}
    public enum Field {}
    public enum Missing {}
    public enum Same {}
    public enum TooLong {}
}

extension Strings.Library.Name.Create {
    public static let action = "Create"
}

extension Strings.Library.Name.Field {
    public static let title = "Playlist name"
}

extension Strings.Library.Name.Missing {
    public static let failed = "Give the playlist a name."
}

extension Strings.Library.Name.Same {
    public static let failed = "That is already its name."
}

extension Strings.Library.Name.TooLong {
    public static func failed(limit: Int) -> String {
        """
        Use a shorter name, up to \(limit) bytes. Plain letters count as 1; accented, \
        non-Latin and emoji characters count as 2 to 4.
        """
    }
}

extension Strings.Library.PlayAll {
    public enum NothingReady {}
    public enum Partial {}
    public static let action = "Play all"
}

extension Strings.Library.PlayAll.NothingReady {
    public static let status = "Nothing here is ready to play yet."
}

extension Strings.Library.PlayAll.Partial {
    public static func failed(count: Int) -> String {
        count == 1
            ? "Couldn't load your whole library, so only \(count) song loaded so far will play."
            : "Couldn't load your whole library, so only \(count) songs loaded so far will play."
    }
}

extension Strings.Library.Playlist {
    public enum AddTracks {}
    public enum Busy {}
    public enum CreateNamed {}
    public enum Delete {}
    public enum DeleteDialog {}
    public enum DeleteNamed {}
    public enum Gone {}
    public enum Load {}
    public enum Loading {}
    public enum More {}
    public enum New {}
    public enum NotLoaded {}
    public enum RemoveTrack {}
    public enum Rename {}
    public enum Summary {}
    public static let empty = "This playlist is empty. Add songs from your library."
}

extension Strings.Library.Playlist.AddTracks {
    public static let action = "Add songs"
}

extension Strings.Library.Playlist.Busy {
    public static let failed = "Another change is still running. Try again in a moment."
}

extension Strings.Library.Playlist.CreateNamed {
    public static func failed(name: String, reason: String) -> String {
        "Couldn't create \(name). \(reason) Try again."
    }
}

extension Strings.Library.Playlist.Delete {
    public static let action = "Delete playlist"
}

extension Strings.Library.Playlist.DeleteDialog {
    public static let body = "The songs stay in your library."
    public static func title(name: String) -> String {
        "Delete \(name)?"
    }
}
