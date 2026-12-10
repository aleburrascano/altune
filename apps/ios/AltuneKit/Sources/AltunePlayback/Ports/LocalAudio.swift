import Foundation

/// Audio kept on the device. The player asks it before the url book, so a track that was saved
/// for offline plays from its file. `AltuneOffline` implements it; the app hands it to
/// `PlaybackFeature`.
@MainActor
public protocol LocalAudioSource: Sendable {
    /// The file to play for a library track, or nil when none is kept (or it may not be played
    /// now): the player then streams.
    func localURL(for trackID: String) -> URL?

    /// The engine could not play the file `localURL` gave. The source must stop offering it, so
    /// the player's next ask streams instead.
    func markUnplayable(trackID: String)
}
