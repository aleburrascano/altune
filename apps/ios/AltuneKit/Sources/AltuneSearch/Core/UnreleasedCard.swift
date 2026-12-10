import Foundation

/// What an unreleased track's card offers. The save states are the same ones a result row shows;
/// the rest are what a track that cannot be saved falls back to.
public enum UnreleasedCardState: Equatable, Sendable {
    case play
    case add
    case saving
    case failed
    case unknown
    case open
    case genius
    case disabled
}

/// The rules are `packages/test-cases/search/unreleased-card.json`, which the web app runs too.
public enum UnreleasedCard {
    public static let albumName = "UNRELEASED"

    /// The result the track is saved as: the best version's title, under the artist.
    public static func asHit(_ track: UnreleasedHit, artistName: String?) -> Hit {
        Hit(
            kind: .track,
            title: track.bestVersionTitle ?? track.title,
            subtitle: artistName,
            imageURL: track.coverURL,
            identityKey: track.identityKey,
            sources: track.audioLinks,
            album: albumName,
            ownership: track.ownership,
            confidence: .medium
        )
    }

    public static func state(for track: UnreleasedHit, artistName: String?) -> UnreleasedCardState {
        if let ownership = track.ownership, ownership.status == .ready { return .play }
        if track.audioLinks.isEmpty { return fallback(for: track) }
        guard let artistName, !artistName.isEmpty else { return .disabled }
        switch asHit(track, artistName: artistName).saveState {
        case .add:
            return .add
        case .saving:
            return .saving
        case .ready:
            return .play
        case .failed:
            return .failed
        case .unknown:
            return .unknown
        }
    }

    private static func fallback(for track: UnreleasedHit) -> UnreleasedCardState {
        if track.openURL != nil { return .open }
        return track.geniusURL == nil ? .disabled : .genius
    }
}
