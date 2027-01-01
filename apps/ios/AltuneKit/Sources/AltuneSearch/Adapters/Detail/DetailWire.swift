import AltuneAPI

extension WireMapping {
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

    static func artistPage(_ wire: Wire.ArtistPageResponse) -> ArtistPage {
        .served(
            wire.sections.map { section in
                ArtistSection(
                    kind: sectionKind(section.kind), items: section.items.map(found),
                    isPartial: wire.partial.contains(section.kind))
            })
    }

    private static func sectionKind(_ wire: Wire.ArtistSectionKind) -> ArtistSectionKind {
        switch wire {
        case .topSongs:
            return .topSongs
        case .albums:
            return .albums
        case .eps:
            return .eps
        case .singles:
            return .singles
        case .live:
            return .live
        case .compilations:
            return .compilations
        case .appearsOn:
            return .appearsOn
        case .fansAlsoLike:
            return .fansAlsoLike
        }
    }
}
