import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "Albums, related tracks, artists and library tracks reach the detail API",
    .timeLimit(.minutes(1)))
struct OpenAPIDetailServerTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")
    private let source = HitSource(provider: "deezer", externalID: "9")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test("album tracks are asked for by source, with the album's title and artist, at most 250")
    func albumTracks() async throws {
        let transport = StubTransport(wire: WireBody.content(items: [WireBody.hit(id: "1")]))

        let list = try await servers(transport).catalog.detail.albumTracks(
            of: source, hint: AlbumHint(title: "Discovery", artist: "Daft Punk"))

        #expect(list == HitList(items: [MappedHit.plain(id: "1")], outcome: .answered))
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/discovery/albums/deezer/9/tracks")
        #expect(sent.query == ["title": "Discovery", "artist": "Daft Punk", "limit": "250"])
    }

    @Test("an album with no artist sends only its title and the limit")
    func albumTracksWithoutArtist() async throws {
        let transport = StubTransport(wire: WireBody.content(items: []))

        _ = try await servers(transport).catalog.detail.albumTracks(
            of: source, hint: AlbumHint(title: "Discovery", artist: nil))

        #expect(transport.requests.first?.query == ["title": "Discovery", "limit": "250"])
    }

    @Test("related tracks are asked for by source, at most 20")
    func relatedTracksLimit() async throws {
        let transport = StubTransport(wire: WireBody.content(items: []))

        _ = try await servers(transport).catalog.detail.relatedTracks(of: source)

        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/discovery/tracks/deezer/9/related")
        #expect(sent.query == ["limit": "20"])
    }

    @Test("an id with a slash or space stays one path segment")
    func pathEncoding() async throws {
        let transport = StubTransport(wire: WireBody.content(items: []))

        _ = try await servers(transport).catalog.detail.relatedTracks(
            of: HitSource(provider: "deezer", externalID: "a/b c"))

        #expect(transport.requests.first?.path == "/v1/discovery/tracks/deezer/a%2Fb%20c/related")
    }

    @Test(
        "a source that is pending or failed is told apart from an empty one",
        arguments: [
            ("ok", ProviderOutcome.answered),
            ("pending", .pending),
            ("timeout", .failed),
            ("error", .failed),
            ("rate_limited", .failed),
            ("circuit_open", .failed),
            ("an unknown status", .failed),
        ]
    )
    func outcomes(status: String, outcome: ProviderOutcome) async throws {
        let known = Schema.ProviderStatusName(rawValue: status)
        let body = WireBody.encoded(WireBody.content(status: known ?? .ok, items: []))
        let transport = StubTransport(
            json: known != nil
                ? body : UnknownWireValue.replacing("status", "ok", with: "something_new", in: body)
        )

        let list = try await servers(transport).catalog.detail.relatedTracks(of: source)

        #expect(list == HitList(items: [], outcome: outcome))
    }

    @Test("artist content is two lists from one call, with the sizes the web page asks for")
    func artistContent() async throws {
        let transport = StubTransport(
            wire: WireBody.artistContent(
                topTracks: WireBody.content(items: [WireBody.hit(id: "1")]),
                albums: WireBody.content(status: .pending, items: [])))

        let content = try await servers(transport).catalog.detail.artistContent(of: source)

        #expect(
            content
                == ArtistContent(
                    topTracks: HitList(items: [MappedHit.plain(id: "1")]),
                    albums: HitList(items: [], outcome: .pending)))
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/discovery/artists/deezer/9/content")
        #expect(sent.query == ["albums_limit": "50", "tracks_limit": "10"])
    }

    @Test("an artist's unreleased hits say whether more are still coming")
    func artistUnreleased() async throws {
        let transport = StubTransport(
            wire: WireBody.artistUnreleased([WireBody.unreleased()], pending: true))

        let list = try await servers(transport).catalog.detail.artistUnreleased(
            of: source, artistName: "Daft Punk", matching: "")

        #expect(
            list
                == UnreleasedList(
                    items: [
                        UnreleasedHit(identityKey: "leak-1", title: "Leak") {
                            $0.releaseDate = "2027-01-01"
                            $0.quality = "Lossless"
                            $0.versions = [
                                UnreleasedVersion(title: "v1"),
                                UnreleasedVersion(title: "v2", label: "Snippet", quality: "Low"),
                            ]
                            $0.openURL = URL(string: "https://open.test/leak")
                            $0.openHost = "open.test"
                            $0.offStreaming = true
                            $0.bestVersionTitle = "Leak"
                        }
                    ], outcome: .pending))
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/discovery/artists/deezer/9/unreleased")
        #expect(sent.query == ["name": "Daft Punk"])
    }

    @Test("a search inside an artist's unreleased hits sends the server's q")
    func artistUnreleasedQuery() async throws {
        let transport = StubTransport(wire: WireBody.artistUnreleased([], pending: false))

        _ = try await servers(transport).catalog.detail.artistUnreleased(
            of: source, artistName: "Daft Punk", matching: "leak")

        #expect(transport.requests.first?.query == ["name": "Daft Punk", "q": "leak"])
    }

    @Test("the library tracks of an album are filtered by its identity key")
    func libraryByAlbum() async throws {
        let transport = StubTransport(wire: WireBody.tracks([WireBody.track()]))

        let page = try await servers(transport).catalog.detail.libraryTracks(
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

        let page = try await servers(transport).catalog.detail.libraryTracks(
            .artist(identityKey: "key-r"), .rereading(nil))

        #expect(
            transport.requests.first?.query == [
                "artist_key": "key-r", "limit": "100", "offset": "0",
            ])
        #expect(page == LibraryTrackPage(items: [], total: 0))
    }

    @Test("a detail call that is refused is a failure of the kind the status says")
    func detailRefusal() async {
        let transport = StubTransport(refusing: 500)

        let result = await #expect(throws: RequestFailure.self) {
            try await servers(transport).catalog.detail.artistContent(of: source)
        }

        #expect(result == .refused(.server))
    }

}

extension OpenAPIDetailServerTests {
    @Test("an album, related tracks or artist the source does not serve is a list that failed")
    func detailNotServed() async throws {
        let transport = StubTransport(refusing: 404)
        let detail = servers(transport).catalog.detail

        let album = try await detail.albumTracks(
            of: source, hint: AlbumHint(title: "A", artist: nil))
        let related = try await detail.relatedTracks(of: source)
        let artist = try await detail.artistContent(of: source)

        #expect(album == HitList(items: [], outcome: .failed))
        #expect(related == HitList(items: [], outcome: .failed))
        #expect(
            artist
                == ArtistContent(
                    topTracks: HitList(items: [], outcome: .failed),
                    albums: HitList(items: [], outcome: .failed)))
    }

    @Test(
        "an artist whose unreleased songs the source does not serve is a source failure, not an empty list"
    )
    func artistUnreleasedNotServed() async throws {
        let transport = StubTransport(refusing: 404)

        let list = try await servers(transport).catalog.detail.artistUnreleased(
            of: source, artistName: "Daft Punk", matching: "")

        #expect(list == UnreleasedList(items: [], outcome: .failed))
    }

    @Test("artist albums carry their record type, and a missing or empty one reads unknown")
    func artistAlbumRecordTypes() async throws {
        let types: [Schema.RecordType?] = [.single, .ep, .compilation, .album, ._empty_, nil]
        let albums = types.enumerated().map {
            WireBody.hit(
                kind: .album, id: "\($0.offset)", extras: Schema.ExtrasDTO(recordType: $0.element))
        }
        let transport = StubTransport(
            wire: WireBody.artistContent(
                topTracks: WireBody.content(items: []), albums: WireBody.content(items: albums)))

        let content = try await servers(transport).catalog.detail.artistContent(of: source)

        let expected: [RecordType] = [
            .single, .extendedPlay, .compilation, .album, .unknown, .unknown,
        ]
        let shown = expected.enumerated().map { album in
            Hit(kind: .album, title: "One More Time") {
                $0.subtitle = "Daft Punk"
                $0.imageURL = URL(string: "https://img.altune.test/\(album.offset).jpg")
                $0.identityKey = IdentityKey("identity-\(album.offset)")
                $0.favoriteKey = FavoriteKey("fav-\(album.offset)")
                $0.sources = [
                    HitSource(provider: "deezer", externalID: ExternalID("\(album.offset)"))
                ]
                $0.recordType = album.element
                $0.resultSignature = "sig"
                $0.confidence = .high
            }
        }
        #expect(
            content == ArtistContent(topTracks: HitList(items: []), albums: HitList(items: shown)))
    }
}
