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
    public enum Featuring {}
    public enum Loading {}
    public enum Name {}
    public enum PlayAll {}
    public enum Playlist {}
    public enum Playlists {}
    public enum Queue {}
    public enum Screen {}
    public enum Search {}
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
    public enum Skipped {}
    public static let action = "Add to playlist"
    public static let empty = "You have no playlists yet. Make one above."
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
    public static let empty = "No albums yet. Save an album to see it."
}

extension Strings.Library.Artist {
    public static let empty = "Nothing from this artist is in your library."
}

extension Strings.Library.Artists {
    public static let empty = "No artists yet. Save a song to see its artist."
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

extension Strings.Library.Featuring {
    public enum Loading {}
    public enum ThisArtist {}
    public static func empty(name: String) -> String {
        "Nothing in your library featuring \(name) yet."
    }
    public static let title = "Featuring"
}

extension Strings.Library.Featuring.Loading {
    public static let status = "Loading songs…"
}

extension Strings.Library.Featuring.ThisArtist {
    public static let title = "this artist"
}

extension Strings.Library.Loading {
    public static let status = "Loading…"
}

extension Strings.Library.Name {
    public enum Create {}
    public enum Field {}
}

extension Strings.Library.Name.Create {
    public static let action = "Create"
}

extension Strings.Library.Name.Field {
    public static let title = "Playlist name"
}

extension Strings.Library.PlayAll {
    public static let action = "Play all"
}

extension Strings.Library.Playlist {
    public enum AddTracks {}
    public enum Delete {}
    public enum Loading {}
    public enum New {}
    public enum RemoveTrack {}
    public enum Rename {}
    public enum Summary {}
    public static let empty = "This playlist is empty. Add songs from your library."
}

extension Strings.Library.Playlist.AddTracks {
    public static let action = "Add songs"
}

extension Strings.Library.Playlist.Delete {
    public static let action = "Delete playlist"
}

extension Strings.Library.Playlist.Loading {
    public static let status = "Loading the playlist…"
}

extension Strings.Library.Playlist.New {
    public static let action = "New playlist"
    public static let title = "New playlist"
}

extension Strings.Library.Playlist.RemoveTrack {
    public static let action = "Remove"
    public static let title = "Remove from playlist"
}

extension Strings.Library.Playlist.Rename {
    public static let action = "Rename"
    public static let title = "Rename playlist"
}

extension Strings.Library.Playlist.Summary {
    public static func body(tracks: String, minutes: Int) -> String {
        "\(tracks) · \(minutes) min"
    }
}

extension Strings.Library.Playlists {
    public static let empty = "No playlists yet. Make one with New playlist."
}

extension Strings.Library.Queue {
    public enum Last {}
}

extension Strings.Library.Queue.Last {
    public static let action = "Add to queue"
}

extension Strings.Library.Screen {
    public static let title = "Library"
}

extension Strings.Library.Search {
    public enum Short {}
    public static let placeholder = "Search your library"
}

extension Strings.Library.Search.Short {
    public static func body(count: Int) -> String {
        "Type at least \(count) characters to search."
    }
}

extension Strings.Library.Select {
    public static let action = "Select"
}

extension Strings.Library.Selection {
    public enum DeselectAll {}
    public enum SelectAll {}
    public enum Selected {}
}

extension Strings.Library.Selection.DeselectAll {
    public static let action = "Deselect all"
}

extension Strings.Library.Selection.SelectAll {
    public static let action = "Select all"
}

extension Strings.Library.Selection.Selected {
    public static func status(count: Int) -> String {
        "\(count) selected"
    }
}

extension Strings.Library.Shuffle {
    public static let action = "Shuffle"
}

extension Strings.Library.Sort {
    public enum Alphabetical {}
    public enum Field {}
    public enum Recent {}
    public enum Year {}
}

extension Strings.Library.Sort.Alphabetical {
    public static let title = "A–Z"
}

extension Strings.Library.Sort.Field {
    public static let title = "Sort by"
}

extension Strings.Library.Sort.Recent {
    public static let title = "Recent"
}

extension Strings.Library.Sort.Year {
    public static let title = "Year"
}

extension Strings.Library.Track {
    public enum Failed {}
    public enum Pending {}
    public enum Play {}
    public enum Ready {}
    public enum Retry {}
}

extension Strings.Library.Track.Failed {
    public static let status = "Download failed"
}

extension Strings.Library.Track.Pending {
    public static let status = "Downloading…"
}

extension Strings.Library.Track.Play {
    public static let action = "Play"
}

extension Strings.Library.Track.Ready {
    public static let status = "In library"
}
