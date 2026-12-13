extension Strings.Library.Track.Details.Bitrate {
    public static func body(kbps: Int) -> String {
        "\(kbps) kbps"
    }
    public static let title = "Bitrate"
}

extension Strings.Library.Track.Details.Close {
    public static let action = "Close"
}

extension Strings.Library.Track.Details.Codec {
    public static let title = "Codec"
}

extension Strings.Library.Track.Details.Downloaded {
    public static let title = "Downloaded"
}

extension Strings.Library.Track.Details.Length {
    public static func body(measured: String, expected: String) -> String {
        "\(measured) (expected \(expected))"
    }
    public static let title = "Length"
}

extension Strings.Library.Track.Details.Loading {
    public static let status = "Loading the file details…"
}

extension Strings.Library.Track.Details.None {
    public static let empty = "No file details are recorded for this song yet."
}

extension Strings.Library.Track.Details.Size {
    public static let title = "File size"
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

extension Strings.Library.Track.Retry {
    public static let action = "Retry download"
}

extension Strings.Library.Track.RetryNamed {
    public static func failed(title: String, reason: String) -> String {
        "Couldn't retry \(title). \(reason) Try again."
    }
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
    public static func failed(reason: String) -> String {
        "Couldn't load your songs. \(reason) Try again."
    }
}

extension Strings.Library.Tracks.NoMatch {
    public static let empty = "No songs match."
}
