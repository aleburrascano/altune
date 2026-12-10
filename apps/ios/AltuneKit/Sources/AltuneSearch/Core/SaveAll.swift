public struct SaveAllOutcome: Equatable, Sendable {
    public let saved: Int
    public let failed: Int

    public init(saved: Int, failed: Int) {
        self.saved = saved
        self.failed = failed
    }

    public var text: String {
        guard failed > 0 else { return "Saved \(saved) to your library." }
        return "Saved \(saved), but \(failed) could not be saved. Try again."
    }
}

public enum SaveAll {
    public static let maximumInFlight = 4

    /// The tracks of an album the server does not mark as owned in any state.
    public static func unsaved(_ tracks: [Hit]) -> [Hit] {
        tracks.filter { $0.kind == .track && $0.ownership == nil }
    }

    /// A track as saved from an album page: what the track lacks, the album fills in.
    public static func newTrack(_ track: Hit, from album: Hit) -> NewTrack {
        NewTrack(
            hit: Hit(
                kind: track.kind,
                title: track.title,
                subtitle: track.subtitle,
                imageURL: track.imageURL ?? album.imageURL,
                identityKey: track.identityKey,
                favoriteKey: track.favoriteKey,
                sources: track.sources,
                year: track.year ?? album.year,
                durationSeconds: track.durationSeconds,
                explicit: track.explicit,
                album: track.album ?? album.title,
                isrc: track.isrc,
                genre: track.genre,
                mbid: track.mbid,
                trackNumber: track.trackNumber,
                previewURL: track.previewURL,
                featuredArtists: track.featuredArtists,
                trackCount: track.trackCount,
                ownership: track.ownership,
                ownedCount: track.ownedCount,
                resultSignature: track.resultSignature
            )
        )
    }
}
