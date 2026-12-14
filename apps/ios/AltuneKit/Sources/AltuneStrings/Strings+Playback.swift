extension Strings {
    public enum Playback {}
}

extension Strings.Playback {
    public enum Current {}
    public enum Lyrics {}
    public enum Mini {}
    public enum NowPlaying {}
    public enum Options {}
    public enum Phase {}
    public enum Play {}
    public enum Player {}
    public enum Preview {}
    public enum Queue {}
    public enum Rate {}
    public enum RepeatMode {}
    public enum Scrubber {}
    public enum Sheet {}
    public enum Shuffle {}
    public enum Sleep {}
    public enum Source {}
    public enum Track {}
    public enum Transport {}
    public enum Volume {}
}

extension Strings.Playback.Current {
    public enum Unavailable {}
}

extension Strings.Playback.Current.Unavailable {
    public static let status = "The song you were playing can't be played right now."
}

extension Strings.Playback.Lyrics {
    public enum Credits {}
    public enum Instrumental {}
    public enum Line {}
    public enum Load {}
    public enum Loading {}
    public enum Open {}
    public enum Unavailable {}
    public static let title = "Lyrics"
}

extension Strings.Playback.Lyrics.Credits {
    public enum Writers {}
}

extension Strings.Playback.Lyrics.Credits.Writers {
    public static func body(writers: String) -> String {
        "Written by \(writers)"
    }
}

extension Strings.Playback.Lyrics.Instrumental {
    public static let label = "Instrumental"
}

extension Strings.Playback.Lyrics.Line {
    public enum Seek {}
}

extension Strings.Playback.Lyrics.Line.Seek {
    public static let hint = "Seeks playback to this line"
}

extension Strings.Playback.Lyrics.Load {
    public static let failed = "Couldn't load lyrics."
}

extension Strings.Playback.Lyrics.Loading {
    public static let status = "Loading lyrics…"
}

extension Strings.Playback.Lyrics.Open {
    public static let label = "View lyrics"
}

extension Strings.Playback.Lyrics.Unavailable {
    public static let empty = "No lyrics for this song."
}

extension Strings.Playback.Mini {
    public enum Open {}
}

extension Strings.Playback.Mini.Open {
    public static let hint = "Opens the player"
}

extension Strings.Playback.NowPlaying {
    public enum Described {}
    public enum Header {}
    public enum Section {}
}

extension Strings.Playback.NowPlaying.Described {
    public static func label(title: String, artist: String) -> String {
        "Now playing: \(title) by \(artist)"
    }
}

extension Strings.Playback.NowPlaying.Header {
    public static let title = "Now Playing"
}

extension Strings.Playback.NowPlaying.Section {
    public static let title = "NOW PLAYING"
}

extension Strings.Playback.Options {
    public static let title = "Player options"
}

extension Strings.Playback.Phase {
    public enum Ended {}
    public enum EndedPreview {}
    public enum Failed {}
}

extension Strings.Playback.Phase.Ended {
    public static let status = "Finished"
}

extension Strings.Playback.Phase.EndedPreview {
    public static let status = "Preview ended"
}

extension Strings.Playback.Phase.Failed {
    public static let status = "Error"
}

extension Strings.Playback.Play {
    public enum Error {}
    public enum Unavailable {}
    public static func failed(reason: String) -> String {
        "Couldn't play this song. \(reason) Try again."
    }
}

extension Strings.Playback.Play.Error {
    public static let failed = "Playback error"
}

extension Strings.Playback.Play.Unavailable {
    public static let failed = "This song can't be played."
}

extension Strings.Playback.Player {
    public enum Close {}
    public enum ComingSoon {}
}

extension Strings.Playback.Player.Close {
    public static let label = "Close player"
}

extension Strings.Playback.Player.ComingSoon {
    public static let status = "The player is coming soon."
}

extension Strings.Playback.Preview {
    public enum Described {}
    public static let title = "Preview"
}

extension Strings.Playback.Preview.Described {
    public static func label(title: String, artist: String) -> String {
        "Preview: \(title) by \(artist)"
    }
}

extension Strings.Playback.Queue {
    public enum Added {}
    public enum AddedMany {}
    public enum Clear {}
    public enum ClearAll {}
    public enum MoveDown {}
    public enum MoveToTop {}
    public enum MoveUp {}
    public enum Open {}
    public enum Options {}
    public enum Remove {}
    public enum RemoveFromQueue {}
    public enum Row {}
    public enum Sheet {}
    public enum UpNext {}
    public enum Upcoming {}
}

extension Strings.Playback.Queue.Added {
    public static let status = "Added to your queue."
}

extension Strings.Playback.Queue.AddedMany {
    public static func status(count: Int) -> String {
        "Added \(count) songs to your queue."
    }
}

extension Strings.Playback.Queue.Clear {
    public static let action = "Clear"
    public static let confirm = "Remove all upcoming songs?"
}

extension Strings.Playback.Queue.ClearAll {
    public static let action = "Clear queue"
}

extension Strings.Playback.Queue.MoveDown {
    public static let action = "Move Down"
}

extension Strings.Playback.Queue.MoveToTop {
    public static let action = "Move to Top"
}

extension Strings.Playback.Queue.MoveUp {
    public static let action = "Move Up"
}

extension Strings.Playback.Queue.Open {
    public static let label = "View queue"
}

extension Strings.Playback.Queue.Options {
    public static func label(title: String) -> String {
        "Options for \(title)"
    }
}

extension Strings.Playback.Queue.Remove {
    public static let action = "Remove"
}

extension Strings.Playback.Queue.RemoveFromQueue {
    public static let action = "Remove from Queue"
}

extension Strings.Playback.Queue.Row {
    public static let hint = "Plays this song now"
    public static func label(title: String, artist: String) -> String {
        "\(title) by \(artist)"
    }
}

extension Strings.Playback.Queue.Sheet {
    public static let title = "Up Next"
}

extension Strings.Playback.Queue.UpNext {
    public static func count(count: Int) -> String {
        count == 1 ? "Up next · \(count) song" : "Up next · \(count) songs"
    }
}

extension Strings.Playback.Queue.Upcoming {
    public static let empty = "No upcoming songs"
}

extension Strings.Playback.Rate {
    public static let title = "Playback speed"
}

extension Strings.Playback.RepeatMode {
    public enum All {}
    public enum Off {}
    public enum One {}
}

extension Strings.Playback.RepeatMode.All {
    public static let label = "Repeat: all"
}

extension Strings.Playback.RepeatMode.Off {
    public static let action = "Repeat: off"
}

extension Strings.Playback.RepeatMode.One {
    public static let label = "Repeat: one"
}

extension Strings.Playback.Scrubber {
    public enum Position {}
    public enum Progress {}
}

extension Strings.Playback.Scrubber.Position {
    public static let label = "Playback position"
}

extension Strings.Playback.Scrubber.Progress {
    public static func label(position: String, duration: String) -> String {
        "\(position) of \(duration)"
    }
}
