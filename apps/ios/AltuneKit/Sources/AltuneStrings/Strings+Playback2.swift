extension Strings.Playback.Sleep.Pausing {
    public static func status(minutes: Int) -> String {
        "Pausing in \(minutes) min"
    }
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
