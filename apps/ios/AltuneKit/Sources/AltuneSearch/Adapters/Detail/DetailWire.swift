import AltuneAPI

extension WireMapping {
    static func hitList(_ wire: Wire.ContentFetchResponseDTO) -> HitList {
        HitList(items: wire.items.map(hit), outcome: outcome(wire.status))
    }

    static func albumPage(_ wire: Wire.AlbumPageResponse) -> AlbumPage {
        let about = wire.album
        let imageURL = webURL(about.imageUrl)
        let tracks = wire.tracks.map { track in
            let sources = track.sources.compactMap(source)
            return Hit(kind: .track, title: track.title) {
                $0.subtitle = byline(track.artists)
                $0.imageURL = imageURL
                $0.identityKey = sources.first.map { IdentityKey($0.reference) }
                $0.sources = sources
                $0.year = about.year
                $0.durationSeconds = track.durationSeconds
                $0.explicit = track.explicit
                $0.album = about.title
                $0.trackNumber = track.trackNumber
                $0.ownership = track.owned.flatMap(ownership)
            }
        }
        let album = Hit(kind: .album, title: about.title) {
            $0.subtitle = byline(about.artists)
            $0.imageURL = imageURL
            $0.identityKey = id(about.identityKey)
            $0.favoriteKey = id(about.favoriteKey)
            $0.sources = about.sources.compactMap(source)
            $0.year = about.year
            $0.explicit = about.explicit
            $0.trackCount = tracks.count
            $0.ownedCount = tracks.filter { $0.ownership != nil }.count
        }
        return AlbumPage(album: album, tracks: tracks)
    }

    private static func byline(_ artists: [String]) -> String? {
        nonEmpty(artists.joined(separator: ", "))
    }

    static func artistContent(_ wire: Wire.ArtistContentResponseDTO) -> ArtistContent {
        ArtistContent(topTracks: hitList(wire.topTracks), albums: hitList(wire.albums))
    }

    static func outcome(_ wire: Wire.ProviderStatusName) -> ProviderOutcome {
        switch wire {
        case .ok:
            return .answered
        case .pending:
            return .pending
        case .timeout, .error, .rateLimited, .circuitOpen:
            return .failed
        }
    }
}
