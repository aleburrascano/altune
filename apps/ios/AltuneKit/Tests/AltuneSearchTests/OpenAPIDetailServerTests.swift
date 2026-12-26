import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "Albums, related tracks, artists and library tracks reach the detail API",
    .timeLimit(.minutes(1)))
struct OpenAPIDetailServerTests {
    private let source = HitSource(provider: "deezer", externalID: "9")

    @Test("an album page is read from the album route by its YouTube id alone, and nothing else")
    func albumPageRoute() async throws {
        let transport = StubTransport(json: AlbumWire.damn)

        _ = try await Rig.liveServers(transport).catalog.detail.albumPage(of: AlbumWire.source)

        let sent = try #require(transport.requests.first)
        #expect(transport.requests.count == 1)
        #expect(sent.method == "GET")
        #expect(sent.path == "/v1/search/albums/MPREb_damn")
        #expect(sent.query.isEmpty)
    }

    @Test("the album page's header is the album, counting its tracks and the ones in the library")
    func albumPageHeader() async throws {
        let transport = StubTransport(json: AlbumWire.damn)

        let page = try await Rig.liveServers(transport).catalog.detail.albumPage(
            of: AlbumWire.source)

        let album = try #require(page?.album)
        #expect(album.kind == .album)
        #expect(album.title == "DAMN.")
        #expect(album.subtitle == "Kendrick Lamar")
        #expect(album.imageURL == URL(string: "https://img.altune.test/damn.jpg"))
        #expect(album.identityKey == "album-damn")
        #expect(album.favoriteKey == "fav-damn")
        #expect(album.sources == [AlbumWire.source])
        #expect(album.year == 2017)
        #expect(album.explicit == true)
        #expect(album.trackCount == 2)
        #expect(album.ownedCount == 1)
        #expect(album.libraryCountText == "1 of 2 in your library")
    }

    @Test("an album page's tracks keep the server's order, its ownership, and the album's facts")
    func albumPageTracks() async throws {
        let transport = StubTransport(json: AlbumWire.damn)

        let page = try await Rig.liveServers(transport).catalog.detail.albumPage(
            of: AlbumWire.source)

        let tracks = try #require(page?.tracks)
        #expect(tracks.map(\.title) == ["DNA.", "HUMBLE."])
        let first = try #require(tracks.first)
        #expect(first.kind == .track)
        #expect(first.subtitle == "Kendrick Lamar")
        #expect(first.imageURL == URL(string: "https://img.altune.test/damn.jpg"))
        #expect(first.identityKey == "youtube:dna-1")
        #expect(first.sources == [HitSource(provider: "youtube", externalID: "dna-1")])
        #expect(first.year == 2017)
        #expect(first.durationSeconds == 185)
        #expect(first.explicit == true)
        #expect(first.album == "DAMN.")
        #expect(first.trackNumber == 2)
        #expect(first.ownership == Ownership(trackID: "u1", status: .ready))
        #expect(tracks.last?.ownership == nil)
        #expect(tracks.last?.trackNumber == 8)
        #expect(tracks.last?.subtitle == "Kendrick Lamar, Guest")
        #expect(tracks.last?.identityKey == "deezer:humble-dz")
        #expect(tracks.last?.explicit == false)
    }

    @Test(
        "an album the server does not know, or refuses as no album, is a missing page",
        arguments: [404, 400])
    func albumPageMissing(status: Int) async throws {
        let transport = StubTransport(refusing: status)

        let page = try await Rig.liveServers(transport).catalog.detail.albumPage(
            of: AlbumWire.source)

        #expect(page == nil)
        #expect(transport.requests.count == 1)
    }

    @Test("an album page the server fails to give is the server's failure, not a missing page")
    func albumPageFails() async {
        let transport = StubTransport(refusing: 503)

        let failure = await #expect(throws: RequestFailure.self) {
            try await Rig.liveServers(transport).catalog.detail.albumPage(of: AlbumWire.source)
        }

        #expect(failure == .refused(.server))
    }

    @Test("an album from a source the album route cannot read is missing and asks nothing")
    func albumPageOtherSource() async throws {
        let transport = StubTransport(json: AlbumWire.damn)

        let page = try await Rig.liveServers(transport).catalog.detail.albumPage(of: source)

        #expect(page == nil)
        #expect(transport.requests.isEmpty)
    }

    @Test("an album id with a slash or space stays one path segment")
    func pathEncoding() async throws {
        let transport = StubTransport(json: AlbumWire.damn)

        _ = try await Rig.liveServers(transport).catalog.detail.albumPage(
            of: HitSource(provider: "youtube", externalID: "a/b c"))

        #expect(transport.requests.first?.path == "/v1/search/albums/a%2Fb%20c")
    }

    @Test(
        "an album page with a release type, source or status the app does not know still opens"
    )
    func albumPageUnknownValues() async throws {
        let body = AlbumWire.damn
            .replacingOccurrences(
                of: "\"release_type\":\"album\"", with: "\"release_type\":\"mixtape\""
            )
            .replacingOccurrences(of: "\"status\":\"ready\"", with: "\"status\":\"archived\"")
            .replacingOccurrences(of: "\"provider\":\"deezer\"", with: "\"provider\":\"tidal\"")
        let transport = StubTransport(json: body)

        let page = try await Rig.liveServers(transport).catalog.detail.albumPage(
            of: AlbumWire.source)

        let tracks = try #require(page?.tracks)
        #expect(page?.album.title == "DAMN.")
        #expect(tracks.first?.ownership == Ownership(trackID: "u1", status: .pending))
        #expect(tracks.last?.sources == [HitSource(provider: "youtube", externalID: "humble-1")])
    }

    @Test("an artist's unreleased songs are read by its YouTube channel, asking the rail's limit")
    func artistUnreleasedRoute() async throws {
        let transport = StubTransport(wire: WireBody.artistUnreleased([], pending: false))

        _ = try await Rig.liveServers(transport).catalog.detail.artistUnreleased(
            of: ArtistWire.source, limit: 20, matching: "")

        let sent = try #require(transport.requests.first)
        #expect(transport.requests.count == 1)
        #expect(sent.method == "GET")
        #expect(sent.path == "/v1/search/artists/UC_daft/unreleased")
        #expect(sent.query == ["limit": "20"])
    }

    @Test("a search inside an artist's unreleased songs sends the box's q and no limit")
    func artistUnreleasedQuery() async throws {
        let transport = StubTransport(wire: WireBody.artistUnreleased([], pending: false))

        _ = try await Rig.liveServers(transport).catalog.detail.artistUnreleased(
            of: ArtistWire.source, limit: nil, matching: "leak")

        #expect(transport.requests.first?.query == ["q": "leak"])
    }

    @Test("an artist's unreleased songs carry the server's count and say whether more are coming")
    func artistUnreleasedCount() async throws {
        let transport = StubTransport(
            wire: WireBody.artistUnreleased([WireBody.unreleased()], count: 37, pending: true))

        let list = try await Rig.liveServers(transport).catalog.detail.artistUnreleased(
            of: ArtistWire.source, limit: 20, matching: "")

        let song = try #require(list.items.first)
        #expect(list.count == 37)
        #expect(list.isPending)
        #expect(list.items.map(\.title) == ["Leak"])
        #expect(song.releaseDate == "2027-01-01")
        #expect(song.quality == "Lossless")
        #expect(song.openURL == URL(string: "https://open.test/leak"))
        #expect(song.openHost == "open.test")
        #expect(song.offStreaming)
        #expect(song.bestVersionTitle == "Leak")
        #expect(
            song.versions == [
                UnreleasedVersion(title: "v1"),
                UnreleasedVersion(title: "v2", label: "Snippet", quality: "Low"),
            ])
    }

    @Test("an artist with no YouTube channel has no unreleased songs to read, and nothing is asked")
    func artistUnreleasedOtherSource() async throws {
        let transport = StubTransport(wire: WireBody.artistUnreleased([], pending: false))

        let list = try await Rig.liveServers(transport).catalog.detail.artistUnreleased(
            of: source, limit: 20, matching: "")

        #expect(!list.isServed)
        #expect(transport.requests.isEmpty)
    }

    @Test("an unknown owned status of an unreleased song is pending, and an unknown link goes")
    func artistUnreleasedUnknownValues() async throws {
        var song = WireBody.unreleased()
        song.owned = .init(status: .ready, trackId: "t-9")
        song.audioLinks = [
            .init(externalId: "v1", provider: .youtube, url: "https://yt.test/v1"),
            .init(externalId: "v2", provider: .soundcloud, url: "https://sc.test/v2"),
        ]
        let body = WireBody.encoded(WireBody.artistUnreleased([song], pending: false))
            .replacingOccurrences(of: "\"status\":\"ready\"", with: "\"status\":\"archived\"")
            .replacingOccurrences(
                of: "\"provider\":\"soundcloud\"", with: "\"provider\":\"somenewsite\"")
        let transport = StubTransport(json: body)

        let list = try await Rig.liveServers(transport).catalog.detail.artistUnreleased(
            of: ArtistWire.source, limit: nil, matching: "")

        let read = try #require(list.items.first)
        #expect(read.ownership == Ownership(trackID: "t-9", status: .pending))
        #expect(read.audioLinks == [HitSource(provider: "youtube", externalID: "v1")])
    }

    @Test("the library tracks of an album are filtered by its identity key")
    func libraryByAlbum() async throws {
        let transport = StubTransport(wire: WireBody.tracks([WireBody.track()]))

        let page = try await Rig.liveServers(transport).catalog.detail.libraryTracks(
            .album(identityKey: "key-a"), .rereading(nil))

        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/tracks")
        #expect(sent.query == ["album_key": "key-a", "limit": "100", "offset": "0"])
        #expect(
            page
                == LibraryTrackPage(
                    items: [
                        LibraryTrack(id: "u1", title: "Song") {
                            $0.artist = "Daft Punk"
                            $0.durationSeconds = 245
                            $0.status = .ready
                        }
                    ], total: 1))
    }

    @Test("the library tracks of an artist are filtered by its identity key")
    func libraryByArtist() async throws {
        let transport = StubTransport(wire: WireBody.tracks([]))

        let page = try await Rig.liveServers(transport).catalog.detail.libraryTracks(
            .artist(identityKey: "key-r"), .rereading(nil))

        #expect(
            transport.requests.first?.query == [
                "artist_key": "key-r", "limit": "100", "offset": "0",
            ])
        #expect(page == LibraryTrackPage(items: [], total: 0))
    }

}

extension OpenAPIDetailServerTests {
    @Test(
        "an artist whose unreleased songs the source does not serve is a source failure, not an empty list"
    )
    func artistUnreleasedNotServed() async throws {
        let transport = StubTransport(refusing: 404)

        let list = try await Rig.liveServers(transport).catalog.detail.artistUnreleased(
            of: ArtistWire.source, limit: 20, matching: "")

        #expect(!list.isServed)
        #expect(list.items.isEmpty)
    }

    @Test("an artist channel whose unreleased songs the server refuses to read is unserved, once")
    func artistUnreleasedRejected() async throws {
        let transport = StubTransport(refusing: 400)

        let list = try? await Rig.liveServers(transport).catalog.detail.artistUnreleased(
            of: ArtistWire.source, limit: 20, matching: "")

        #expect(list?.isServed == false)
        #expect(list?.items.isEmpty == true)
        #expect(transport.requests.count == 1)
    }
}
