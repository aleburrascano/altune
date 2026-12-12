extension Strings.Library.Playlist.Delete {
    public static let action = "Delete playlist"
}

extension Strings.Library.Playlist.DeleteDialog {
    public static let body = "The songs stay in your library."
    public static func title(name: String) -> String {
        "Delete \(name)?"
    }
}

extension Strings.Library.Playlist.DeleteNamed {
    public static func failed(name: String, reason: String) -> String {
        "Couldn't delete \(name). \(reason) Try again."
    }
}

extension Strings.Library.Playlist.Gone {
    public static let body = "It was deleted. Go back to your library."
    public static let title = "This playlist no longer exists"
}

extension Strings.Library.Playlist.Load {
    public static func failed(reason: String) -> String {
        "Couldn't load the playlist. \(reason) Try again."
    }
}

extension Strings.Library.Playlist.Loading {
    public static let status = "Loading the playlist…"
}

extension Strings.Library.Playlist.More {
    public static let action = "More"
}

extension Strings.Library.Playlist.MoveDown {
    public static let action = "Move down"
}

extension Strings.Library.Playlist.MoveUp {
    public static let action = "Move up"
}

extension Strings.Library.Playlist.New {
    public static let action = "New playlist"
    public static let title = "New playlist"
}

extension Strings.Library.Playlist.NotLoaded {
    public static let failed = "The playlist has not loaded yet. Try again in a moment."
}

extension Strings.Library.Playlist.RemoveFromNamed {
    public static func failed(name: String, reason: String) -> String {
        "Couldn't remove from \(name). \(reason) Try again."
    }
}

extension Strings.Library.Playlist.RemoveTrack {
    public enum None {}
    public static let action = "Remove"
    public static let title = "Remove from playlist"
}

extension Strings.Library.Playlist.RemoveTrack.None {
    public static let failed = "Choose a song to remove."
}

extension Strings.Library.Playlist.Rename {
    public static let action = "Rename"
    public static let title = "Rename playlist"
}

extension Strings.Library.Playlist.RenameNamed {
    public static func failed(name: String, reason: String) -> String {
        "Couldn't rename \(name). \(reason) Try again."
    }
}

extension Strings.Library.Playlist.Reorder {
    public static func failed(name: String, reason: String) -> String {
        "Couldn't reorder \(name). \(reason) Try again."
    }
}

extension Strings.Library.Playlist.Summary {
    public static func body(tracks: String, minutes: Int) -> String {
        "\(tracks) · \(minutes) min"
    }
}

extension Strings.Library.Playlists {
    public static let empty = "No playlists yet. Make one with New playlist."
    public static func failed(reason: String) -> String {
        "Couldn't load your playlists. \(reason) Try again."
    }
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

extension Strings.Library.SearchHistory {
    public enum Cleared {}
}

extension Strings.Library.SearchHistory.Cleared {
    public static let status = "Search history cleared."
}

extension Strings.Library.Select {
    public static let action = "Select"
}

extension Strings.Library.Selection {
    public enum DeleteDialog {}
    public enum DeselectAll {}
    public enum Partial {}
    public enum SelectAll {}
    public enum Selected {}
    public enum Skipped {}
}

extension Strings.Library.Selection.DeleteDialog {
    public static let body = "They leave your library. This cannot be undone."
    public static func title(count: Int) -> String {
        count == 1 ? "Delete \(count) song?" : "Delete \(count) songs?"
    }
}

extension Strings.Library.Selection.DeselectAll {
    public static let action = "Deselect all"
}

extension Strings.Library.Selection.Partial {
    public static func failed(failed: Int, requested: Int, reason: String) -> String {
        "\(failed) of \(requested) songs could not be removed. \(reason) Try again."
    }
}

extension Strings.Library.Selection.SelectAll {
    public static let action = "Select all"
}

extension Strings.Library.Selection.Selected {
    public static func status(count: Int) -> String {
        "\(count) selected"
    }
}

extension Strings.Library.Selection.Skipped {
    public static func failed(failed: Int, requested: Int) -> String {
        "\(failed) of \(requested) songs could not be removed. Try again."
    }
}

extension Strings.Library.Shuffle {
    public static let action = "Shuffle"
}

extension Strings.Library.Sort {
    public enum Alphabetical {}
    public enum Current {}
    public enum Field {}
    public enum Recent {}
    public enum Year {}
}

extension Strings.Library.Sort.Alphabetical {
    public static let title = "A–Z"
}

extension Strings.Library.Sort.Current {
    public static func title(sort: String) -> String {
        "Sort: \(sort)"
    }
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
    public enum DeleteDialog {}
    public enum DeleteFromLibrary {}
    public enum Failed {}
    public enum More {}
    public enum Number {}
    public enum NumberNamed {}
    public enum Pending {}
    public enum Play {}
    public enum Reacquire {}
    public enum ReacquireNamed {}
    public enum Ready {}
    public enum RemoveDialog {}
    public enum RemoveNamed {}
    public enum Retry {}
    public enum RetryNamed {}
    public enum Working {}
}

extension Strings.Library.Track.DeleteDialog {
    public static let body = "It leaves your library. This cannot be undone."
    public static func title(title: String) -> String {
        "Delete \(title)?"
    }
}

extension Strings.Library.Track.DeleteFromLibrary {
    public static let action = "Delete from library"
}

extension Strings.Library.Track.Failed {
    public static let status = "Download failed"
}

extension Strings.Library.Track.More {
    public static func label(title: String) -> String {
        "More actions for \(title)"
    }
}

extension Strings.Library.Track.Number {
    public static let action = "Set track number"
    public static let title = "Track number"
}

extension Strings.Library.Track.NumberNamed {
    public static func failed(title: String, reason: String) -> String {
        "Couldn't set the track number of \(title). \(reason) Try again."
    }
}

extension Strings.Library.Track.Pending {
    public static let status = "Downloading…"
}

extension Strings.Library.Track.Play {
    public static let action = "Play"
    public static func label(title: String) -> String {
        "Play \(title)"
    }
}

extension Strings.Library.Track.Reacquire {
    public static let action = "Re-acquire audio"
}

extension Strings.Library.Track.ReacquireNamed {
    public static func failed(title: String, reason: String) -> String {
        "Couldn't re-acquire \(title). \(reason) Try again."
    }
}

extension Strings.Library.Track.Ready {
    public static let status = "In library"
}

extension Strings.Library.Track.RemoveDialog {
    public static let body = "It stays in your library."
    public static func title(title: String) -> String {
        "Remove \(title)?"
    }
}

extension Strings.Library.Track.RemoveNamed {
    public static func failed(title: String, reason: String) -> String {
        "Couldn't remove \(title). \(reason) Try again."
    }
}
