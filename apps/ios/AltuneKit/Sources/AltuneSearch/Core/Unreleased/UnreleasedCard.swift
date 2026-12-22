import Foundation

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

package enum UnreleasedCard {
    package static let albumName = "UNRELEASED"

    package static func asHit(_ track: UnreleasedHit, artistName: String?) -> Hit {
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

    package static func state(
        for track: UnreleasedHit, artistName: String?
    ) -> UnreleasedCardState {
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
