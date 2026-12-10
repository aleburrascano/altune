import AltunePlayback
import AltuneSearch
import Foundation

extension QueueTrack {
    /// A search result that is in the library, as the queue holds it.
    public init(_ track: PlayTrack) {
        self = .library(
            id: track.trackID,
            title: track.title,
            artist: track.artist,
            artworkURL: track.artworkURL,
            durationSeconds: track.durationSeconds.map(Double.init),
            resultSignature: track.resultSignature,
            searchID: track.searchID)
    }
}

/// What the search screens ask of the player. They call it on the main actor, from their models.
public struct SearchPlayback: PlaybackPort {
    private let player: PlayerController

    public init(player: PlayerController) {
        self.player = player
    }

    public func play(_ request: PlayRequest) -> PlayOutcome {
        MainActor.assumeIsolated {
            switch request {
            case .library(let tracks):
                guard !tracks.isEmpty else { return PlayOutcome(started: false, notice: nil) }
                player.playTracks(tracks.map(QueueTrack.init), startIndex: 0)
            case .preview(let url, let title):
                player.playTracks([.preview(url: url, title: title)], startIndex: 0)
            }
            return PlayOutcome(started: true, notice: nil)
        }
    }
}
