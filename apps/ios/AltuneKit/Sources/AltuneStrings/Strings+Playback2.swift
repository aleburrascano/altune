extension Strings.Playback.Sheet {
    public enum Done {}
}

extension Strings.Playback.Sheet.Done {
    public static let action = "Done"
}

extension Strings.Playback.Shuffle {
    public enum Disable {}
    public enum Enable {}
}

extension Strings.Playback.Shuffle.Disable {
    public static let label = "Disable shuffle"
}

extension Strings.Playback.Shuffle.Enable {
    public static let label = "Enable shuffle"
}

extension Strings.Playback.Sleep {
    public enum Cancel {}
    public enum Duration {}
    public enum Pausing {}
    public static let title = "Sleep timer"
}

extension Strings.Playback.Sleep.Cancel {
    public static let action = "Turn off sleep timer"
}

extension Strings.Playback.Sleep.Duration {
    public static func title(minutes: Int) -> String {
        "\(minutes) minutes"
    }
}

extension Strings.Playback.Sleep.Pausing {
    public static func status(minutes: Int) -> String {
        "Pausing in \(minutes) min"
    }
}

extension Strings.Playback.Source {
    public enum Library {}
    public enum Playlist {}
    public enum UnnamedPlaylist {}
}

extension Strings.Playback.Source.Library {
    public static let label = "Playing from your library"
}

extension Strings.Playback.Source.Playlist {
    public static func label(name: String) -> String {
        "Playing from \(name)"
    }
}

extension Strings.Playback.Source.UnnamedPlaylist {
    public static let label = "Playing from a playlist"
}

extension Strings.Playback.Track {
    public enum UnknownArtist {}
}

extension Strings.Playback.Track.UnknownArtist {
    public static let title = "Unknown artist"
}

extension Strings.Playback.Transport {
    public enum NextTrack {}
    public enum Pause {}
    public enum Play {}
    public enum PreviousTrack {}
    public enum Replay {}
    public enum Retry {}
    public enum Skip {}
}

extension Strings.Playback.Transport.NextTrack {
    public static let action = "Next song"
}

extension Strings.Playback.Transport.Pause {
    public static let action = "Pause"
}

extension Strings.Playback.Transport.Play {
    public static let action = "Play"
}

extension Strings.Playback.Transport.PreviousTrack {
    public static let action = "Previous song"
}

extension Strings.Playback.Transport.Replay {
    public static let action = "Play again"
}

extension Strings.Playback.Transport.Retry {
    public static let action = "Retry"
}

extension Strings.Playback.Transport.Skip {
    public static let action = "Skip song"
}

extension Strings.Playback.Volume {
    public static let title = "Volume"
}
