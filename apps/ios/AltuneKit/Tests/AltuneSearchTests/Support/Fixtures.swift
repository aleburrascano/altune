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
        return Hit(
            kind: .track,
            title: name,
            subtitle: artist,
            imageURL: URL(string: "https://img.altune.test/\(id).jpg"),
            identityKey: "identity-\(id)",
            favoriteKey: FakeFavoritesServer.key(kind: .track, title: name, subtitle: artist),
            sources: [source(id)],
            year: 2001,
            durationSeconds: 245,
            album: "Discovery",
            previewURL: preview ? URL(string: "https://preview.altune.test/\(id).mp3") : nil,
            ownership: owned
        )
    }

    static func album(
        _ id: String = "a1",
        title: String? = nil,
        ownedCount: Int? = nil,
        trackCount: Int? = nil
    ) -> Hit {
        let name = title ?? "Album \(id)"
        return Hit(
            kind: .album,
            title: name,
            subtitle: "Daft Punk",
            identityKey: "identity-\(id)",
            favoriteKey: FakeFavoritesServer.key(kind: .album, title: name, subtitle: "Daft Punk"),
            sources: [source(id)],
            year: 2001,
            trackCount: trackCount,
            ownedCount: ownedCount
        )
    }

    static func artist(_ id: String = "r1", ownedCount: Int? = nil) -> Hit {
        Hit(
            kind: .artist,
            title: "Artist \(id)",
            identityKey: "identity-\(id)",
            favoriteKey: FakeFavoritesServer.key(
                kind: .artist, title: "Artist \(id)", subtitle: nil),
            sources: [source(id)],
            ownedCount: ownedCount
        )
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
        SearchPage(
            query: query,
            offset: offset,
            hasMore: hasMore,
            isPartial: partial,
            searchID: searchID,
            topResult: top,
            sections: sections ?? [],
            results: results
        )
    }
}
