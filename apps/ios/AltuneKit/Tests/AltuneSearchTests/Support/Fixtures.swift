import AltuneSearch
import AltuneSearchTesting
import Foundation

enum Fixture {
    static let provider = "deezer"

    static func source(_ id: String) -> HitSource {
        HitSource(provider: Provider(provider), externalID: ExternalID(id))
    }

    static func track(
        _ id: String = "t1",
        title: String? = nil,
        artist: String = "Daft Punk",
        owned: Ownership? = nil,
        preview: Bool = false
    ) -> Hit {
        let name = title ?? "Song \(id)"
        return Hit(kind: .track, title: name) {
            $0.subtitle = artist
            $0.imageURL = URL(string: "https://img.altune.test/\(id).jpg")
            $0.identityKey = "identity-\(id)"
            $0.favoriteKey = FakeFavoritesServer.key(kind: .track, title: name, subtitle: artist)
            $0.sources = [source(id)]
            $0.year = 2001
            $0.durationSeconds = 245
            $0.album = "Discovery"
            $0.previewURL = preview ? URL(string: "https://preview.altune.test/\(id).mp3") : nil
            $0.ownership = owned
        }
    }

    static func album(
        _ id: String = "a1",
        title: String? = nil,
        ownedCount: Int? = nil,
        trackCount: Int? = nil
    ) -> Hit {
        let name = title ?? "Album \(id)"
        return Hit(kind: .album, title: name) {
            $0.subtitle = "Daft Punk"
            $0.identityKey = "identity-\(id)"
            $0.favoriteKey = FakeFavoritesServer.key(
                kind: .album, title: name, subtitle: "Daft Punk")
            $0.sources = [source(id)]
            $0.year = 2001
            $0.trackCount = trackCount
            $0.ownedCount = ownedCount
        }
    }

    static func artist(_ id: String = "r1", ownedCount: Int? = nil) -> Hit {
        Hit(kind: .artist, title: "Artist \(id)") {
            $0.identityKey = "identity-\(id)"
            $0.favoriteKey = FakeFavoritesServer.key(
                kind: .artist, title: "Artist \(id)", subtitle: nil)
            $0.sources = [source(id)]
            $0.ownedCount = ownedCount
        }
    }

    static func owned(_ status: OwnedStatus, id: String = "u1") -> Ownership {
        Ownership(trackID: TrackID(id), status: status)
    }

    static func page(
        _ results: [Hit],
        query: String = "daft",
        offset: Int = 0,
        hasMore: Bool = false,
        searchID: SearchID? = "search-1",
        partial: Bool = false,
        top: Hit? = nil,
        sections: [HitSection]? = nil
    ) -> SearchPage {
        SearchPage(query: query) {
            $0.offset = offset
            $0.hasMore = hasMore
            $0.isPartial = partial
            $0.searchID = searchID
            $0.topResult = top
            $0.sections = sections ?? []
            $0.results = results
        }
    }

    static func leak(_ id: String, versions: Int = 0) -> UnreleasedHit {
        UnreleasedHit(identityKey: IdentityKey(id), title: "Leak \(id)") {
            $0.versions = (0..<versions).map { UnreleasedVersion(title: "v\($0)") }
        }
    }

    static func libraryTracks(_ count: Int) -> [LibraryTrack] {
        (0..<count).map {
            LibraryTrack(id: "u\($0)", title: "Song") {
                $0.artist = "Daft Punk"
                $0.status = .ready
            }
        }
    }
}
