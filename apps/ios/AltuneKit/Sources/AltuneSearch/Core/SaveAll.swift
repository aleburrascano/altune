import AltuneStrings

package struct SaveAllOutcome: Equatable, Sendable {
    public let saved: Int
    public let failed: Int

    package init(saved: Int, failed: Int) {
        self.saved = saved
        self.failed = failed
    }

    public var text: String {
        guard failed > 0 else { return Strings.Search.Album.Saved.status(count: saved) }
        return Strings.Search.Album.SaveAll.failed(saved: saved, failed: failed)
    }
}

public enum SaveAll {
    package static let maximumInFlight = 4

    package static func unsaved(_ tracks: [Hit]) -> [Hit] {
        tracks.filter { $0.kind == .track && $0.ownership == nil }
    }

    package static func newTrack(_ track: Hit, from album: Hit) -> NewTrack {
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
