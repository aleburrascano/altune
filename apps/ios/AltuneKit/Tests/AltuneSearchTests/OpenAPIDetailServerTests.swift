import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct OpenAPIDetailServerTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")
    private let source = HitSource(provider: "deezer", externalID: "9")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test("album tracks are asked for by source, with the album's title and artist")
    func albumTracks() async throws {
        let transport = StubTransport(wire: WireBody.content(items: [WireBody.hit(id: "1")]))

        let list = try await servers(transport).detail.albumTracks(
            of: source, hint: AlbumHint(title: "Discovery", artist: "Daft Punk"))

        #expect(list.items.count == 1)
        #expect(list.outcome == .answered)
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/discovery/albums/deezer/9/tracks")
        #expect(sent.query == ["title": "Discovery", "artist": "Daft Punk"])
    }

    @Test("an album with no artist sends only its title")
    func albumTracksWithoutArtist() async throws {
        let transport = StubTransport(wire: WireBody.content(items: []))

        _ = try await servers(transport).detail.albumTracks(
            of: source, hint: AlbumHint(title: "Discovery", artist: nil))

        #expect(transport.requests.first?.query == ["title": "Discovery"])
    }

    @Test("an id with a slash or space stays one path segment")
    func pathEncoding() async throws {
        let transport = StubTransport(wire: WireBody.content(items: []))

        _ = try await servers(transport).detail.relatedTracks(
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

        let list = try await servers(transport).detail.relatedTracks(of: source)

        #expect(list.outcome == outcome)
        #expect(list.items.isEmpty)
    }

    @Test("artist content is two lists from one call, with the sizes the web page asks for")
    func artistContent() async throws {
        let transport = StubTransport(
            wire: WireBody.artistContent(
                topTracks: WireBody.content(items: [WireBody.hit(id: "1")]),
                albums: WireBody.content(status: .pending, items: [])))

        let content = try await servers(transport).detail.artistContent(of: source)

        #expect(content.topTracks.items.count == 1)
        #expect(content.albums.outcome == .pending)
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/discovery/artists/deezer/9/content")
        #expect(sent.query == ["albums_limit": "50", "tracks_limit": "10"])
    }

    @Test("an artist's unreleased hits say whether more are still coming")
    func artistUnreleased() async throws {
        let transport = StubTransport(
            wire: WireBody.artistUnreleased([WireBody.unreleased()], pending: true))

        let list = try await servers(transport).detail.artistUnreleased(
            of: source, artistName: "Daft Punk", matching: "")

        #expect(list.isPending)
        #expect(list.items.map(\.identityKey) == ["leak-1"])
        #expect(list.items.first?.quality == "Lossless")
        #expect(
            list.items.first?.versions == [
                UnreleasedVersion(title: "v1"),
                UnreleasedVersion(title: "v2", label: "Snippet", quality: "Low"),
            ])
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/discovery/artists/deezer/9/unreleased")
        #expect(sent.query == ["name": "Daft Punk"])
    }

    @Test("a search inside an artist's unreleased hits sends the server's q")
    func artistUnreleasedQuery() async throws {
        let transport = StubTransport(wire: WireBody.artistUnreleased([], pending: false))

        _ = try await servers(transport).detail.artistUnreleased(
            of: source, artistName: "Daft Punk", matching: "leak")

        #expect(transport.requests.first?.query == ["name": "Daft Punk", "q": "leak"])
    }

    @Test("the library tracks of an album are filtered by its identity key")
    func libraryByAlbum() async throws {
        let transport = StubTransport(wire: WireBody.tracks([WireBody.track()]))

        let page = try await servers(transport).detail.libraryTracks(.album(identityKey: "key-a"))

        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/tracks")
        #expect(sent.query == ["album_key": "key-a", "limit": "100"])
        #expect(page.total == 1)
        #expect(page.items.first?.durationSeconds == 245)
        #expect(page.items.first?.status == .ready)
    }

    @Test("the library tracks of an artist are filtered by its identity key")
    func libraryByArtist() async throws {
        let transport = StubTransport(wire: WireBody.tracks([]))

        let page = try await servers(transport).detail.libraryTracks(.artist(identityKey: "key-r"))

        #expect(transport.requests.first?.query == ["artist_key": "key-r", "limit": "100"])
        #expect(page == LibraryTrackPage(items: [], total: 0))
    }

    @Test("a library track with a status the app does not know reads as downloading")
    func libraryUnknownStatus() async throws {
        let body = WireBody.encoded(WireBody.tracks([WireBody.track(status: .ready)]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing(
                "acquisition_status", "ready", with: "quarantined", in: body))

        let page = try await servers(transport).detail.libraryTracks(.album(identityKey: "k"))

        #expect(page.items.first?.status == .pending)
        #expect(page.items.first.map(LibraryRowValue.init)?.status == "4:05 · Downloading…")
    }

    @Test(
        "a detail call that is refused is a failure of the kind the status says",
        arguments: [
            (500, RequestFailure.refused(.server)), (504, .timedOut),
        ]
    )
    func detailRefusals(status: Int, failure: RequestFailure) async {
        let transport = StubTransport(refusing: status)

        let result = await #expect(throws: RequestFailure.self) {
            try await servers(transport).detail.artistContent(of: source)
        }

        #expect(result == failure)
    }

    @Test("favourites are listed, and an entry with no key is left out")
    func favouritesList() async throws {
        let body = WireBody.encoded(
            WireBody.favorites([
                WireBody.favorite(key: "fav-1", title: "Song", subtitle: "Daft Punk"),
                WireBody.favorite(kind: .artist, key: "fav-2", title: "Show"),
                WireBody.favorite(kind: .album, key: "", title: "No key"),
            ]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing("kind", "artist", with: "podcast", in: body))

        let list = try await servers(transport).favorites.list()

        #expect(list.entries.map(\.key) == ["fav-1", "fav-2"])
        #expect(list.entries.map(\.kind) == [.track, .other])
        #expect(list.total == 3)
    }

    @Test("adding and removing a favourite send the same body")
    func favouritesChange() async throws {
        let transport = StubTransport { sent in
            sent.method == "PUT"
                ? .wire(200, WireBody.favorite(key: "fav-1", title: "Song"))
                : .empty(204)
        }
        let ref = FavoriteRef(
            kind: .track, title: "Song", subtitle: nil,
            imageURL: URL(string: "https://img.altune.test/1.jpg"))

        _ = try await servers(transport).favorites.add(ref)
        try await servers(transport).favorites.remove(ref)

        let sent = transport.requests
        #expect(sent.map(\.method) == ["PUT", "DELETE"])
        #expect(sent.map(\.path) == ["/v1/discovery/favorites", "/v1/discovery/favorites"])
        let body = try #require(
            try JSONSerialization.jsonObject(with: Data(sent[0].body.utf8)) as? [String: String])
        #expect(
            body == [
                "kind": "track", "title": "Song", "subtitle": "",
                "image_url": "https://img.altune.test/1.jpg",
            ])
        #expect(sent[0].body == sent[1].body)
    }

    @Test("a favourite the server cannot store is a failure")
    func favouriteRefused() async {
        let transport = StubTransport(refusing: 500)

        let result = await #expect(throws: RequestFailure.self) {
            try await servers(transport).favorites.add(
                FavoriteRef(kind: .track, title: "Song", subtitle: nil, imageURL: nil))
        }

        #expect(result == .refused(.server))
    }

    @Test(
        "a saved track is posted with every field and read back with its status",
        arguments: [200, 201]
    )
    func addTrack(status: Int) async throws {
        let transport = StubTransport(
            status: status, wire: WireBody.track(status: .pending, id: "u7"))
        let hit = Hit(
            kind: .track, title: "One More Time", subtitle: "Daft Punk",
            sources: [HitSource(provider: "deezer", externalID: "9")],
            year: 2000, durationSeconds: 320, album: "Discovery", isrc: "FR1",
            featuredArtists: ["Romanthony"])

        let saved = try await servers(transport).library.addTrack(NewTrack(hit: hit))

        #expect(saved == SavedTrack(id: "u7", status: .pending))
        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/tracks")
        let body = try #require(
            try JSONSerialization.jsonObject(with: Data(sent.body.utf8)) as? [String: Any])
        #expect(body["title"] as? String == "One More Time")
        #expect(body["artist"] as? String == "Daft Punk")
        #expect(body["duration_seconds"] as? Int == 320)
        #expect(body["isrc"] as? String == "FR1")
        let sources = try #require(body["sources"] as? [[String: String]])
        #expect(sources == [["provider": "deezer", "external_id": "9"]])
        let featured = try #require(body["featured_artists"] as? [[String: String]])
        #expect(featured == [["name": "Romanthony"]])
    }

    @Test(
        "a save that is refused says why",
        arguments: [
            (429, RequestFailure.refused(.rateLimited)),
            (413, .refused(.rejected)),
            (503, .refused(.server)),
        ]
    )
    func addTrackRefused(status: Int, failure: RequestFailure) async {
        let transport = StubTransport(refusing: status)

        let result = await #expect(throws: RequestFailure.self) {
            try await servers(transport).library.addTrack(
                NewTrack(hit: Hit(kind: .track, title: "x")))
        }

        #expect(result == failure)
    }

    @Test("a retry posts to the track's own address")
    func retryDownload() async throws {
        let transport = StubTransport(emptyReply: 202)

        let outcome = try await servers(transport).library.retryDownload(trackID: "a b")

        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/tracks/a%20b/retry")
        #expect(outcome == .started)
    }

    @Test(
        "a retry of a track that is not failed or no longer there says so",
        arguments: [(409, RetryOutcome.notFailed), (404, .gone)]
    )
    func retryRefused(status: Int, outcome: RetryOutcome) async throws {
        let transport = StubTransport(refusing: status)

        let answer = try await servers(transport).library.retryDownload(trackID: "u1")

        #expect(answer == outcome)
    }
}

extension OpenAPIDetailServerTests {
    @Test("an album, related tracks or artist the source does not serve is a list that failed")
    func detailNotServed() async throws {
        let transport = StubTransport(refusing: 404)
        let detail = servers(transport).detail

        let album = try await detail.albumTracks(
            of: source, hint: AlbumHint(title: "A", artist: nil))
        let related = try await detail.relatedTracks(of: source)
        let artist = try await detail.artistContent(of: source)

        #expect(album == HitList(items: [], outcome: .failed))
        #expect(related == HitList(items: [], outcome: .failed))
        #expect(artist == ArtistContent(topTracks: album, albums: album))
    }

    @Test("an artist whose unreleased songs the source does not serve has none, not an error")
    func artistUnreleasedNotServed() async throws {
        let transport = StubTransport(refusing: 404)

        let list = try await servers(transport).detail.artistUnreleased(
            of: source, artistName: "Daft Punk", matching: "")

        #expect(list == UnreleasedList(items: [], isPending: false))
    }

    @Test("a favourite the server refuses as a conflict means the favourites are full")
    func favouritesFull() async throws {
        let transport = StubTransport(refusing: 409)

        let outcome = try await servers(transport).favorites.add(
            FavoriteRef(kind: .track, title: "Song", subtitle: nil, imageURL: nil))

        #expect(outcome == .full)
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

        let content = try await servers(transport).detail.artistContent(of: source)

        #expect(
            content.albums.items.map(\.recordType)
                == [.single, .extendedPlay, .compilation, .album, .unknown, .unknown])
    }
}
