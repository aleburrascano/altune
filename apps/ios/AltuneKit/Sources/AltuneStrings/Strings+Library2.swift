extension Strings.Library.Selection.DeleteDialog {
    public static let body = "They leave your library. This cannot be undone."
    public static func title(count: Int) -> String {
        count == 1 ? "Delete \(count) song?" : "Delete \(count) songs?"
    }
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
    public enum Pending {}
    public enum Play {}
    public enum Ready {}
    public enum RemoveDialog {}
    public enum Retry {}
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

extension Strings.Library.Track.Pending {
    public static let status = "Downloading…"
}

extension Strings.Library.Track.Play {
    public static let action = "Play"
    public static func label(title: String) -> String {
        "Play \(title)"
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

extension Strings.Library.Track.Retry {
    public static let action = "Retry download"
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
}

extension Strings.Library.Tracks.NoMatch {
    public static let empty = "No songs match."
}
