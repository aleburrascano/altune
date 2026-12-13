import AltuneLibrary
import AltuneShared
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct OpenAPIServersTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport, token: String? = "tok-1") -> LibraryServers {
        LiveLibrary.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: token))
    }

    @Test("a track page asks for the sort, search and offset, with the token, and maps the rows")
    func tracksRequest() async throws {
        let transport = StubTransport(
            json: Json.tracks(
                [Json.track(artwork: "\"https://img.altune.test/a.jpg\"")], hasMore: true))

        let page = try await servers(transport).library.tracks(
            in: .all, PageRequest(query: "daft", sort: .alphabetical, offset: 50))

        let sent = try #require(transport.requests.first)
        #expect(sent.method == "GET")
        #expect(sent.path == "/v1/tracks")
        #expect(sent.query == ["q": "daft", "sort": "az", "limit": "50", "offset": "50"])
        #expect(sent.authorization == "Bearer tok-1")
        #expect(page.hasMore)
        #expect(
            page.items == [
                LibraryEntry(
                    id: "t1", title: "Song", artist: "Daft Punk", album: "Discovery",
                    artworkURL: URL(string: "https://img.altune.test/a.jpg"),
                    durationSeconds: 246, status: .ready, addedAt: Self.jan1)
            ])
    }

    @Test("the first page sends no offset and no empty search")
    func firstPage() async throws {
        let transport = StubTransport(json: Json.tracks([]))
        _ = try await servers(transport).library.tracks(in: .all, PageRequest())
        #expect(transport.requests.first?.query == ["limit": "50"])
    }

    @Test("an album's or artist's tracks are asked for by identity key")
    func scopes() async throws {
        let transport = StubTransport(json: Json.tracks([]))
        let library = servers(transport).library
        _ = try await library.tracks(in: .album(identityKey: "i/1"), PageRequest())
        _ = try await library.tracks(in: .artist(identityKey: "a1"), PageRequest())
        #expect(transport.requests[0].query["album_key"] == "i/1")
        #expect(transport.requests[1].query["artist_key"] == "a1")
    }

    @Test("a status the app does not know reads as downloading, and a bad link is dropped")
    func oddValues() async throws {
        let transport = StubTransport(
            json: Json.tracks([
                Json.track(status: "quarantined", artwork: "\"javascript:alert(1)\"")
            ]))
        let page = try await servers(transport).library.tracks(in: .all, PageRequest())
        #expect(page.items.first?.status == .pending)
        #expect(page.items.first?.artworkURL == nil)
    }

    @Test("albums and artists map their groups and total")
    func groups() async throws {
        let albums = StubTransport(
            json: """
                {"items":[{"key":"k","identity_key":"i","album":"Discovery","artist":"Daft Punk",
                 "artwork_url":null,"year":2001,"track_count":14,"most_recent_added_at":"x"}],"total":1}
                """)
        let page = try await servers(albums).library.albums(PageRequest(sort: .year))
        #expect(albums.requests.first?.path == "/v1/library/albums")
        #expect(albums.requests.first?.query["sort"] == "year")
        #expect(
            page.items == [
                AlbumGroup(
                    key: "k", identityKey: "i", album: "Discovery", artist: "Daft Punk",
                    year: 2001, trackCount: 14)
            ])

        let artists = StubTransport(
            json: """
                {"items":[{"key":"k","identity_key":"i","artist":"Daft Punk","artwork_url":null,
                 "track_count":14,"most_recent_added_at":"x"}],"total":1}
                """)
        let group = try await servers(artists).library.artists(PageRequest())
        #expect(artists.requests.first?.path == "/v1/library/artists")
        #expect(group.items.first?.artist == "Daft Punk")
    }

    @Test("the featuring list sends the name and ids it has")
    func featuring() async throws {
        let transport = StubTransport(json: "{\"items\":[\(Json.track())],\"total\":1}")
        let list = try await servers(transport).library.featuring(
            FeaturedArtist(name: "Ann", mbid: "m1", deezerID: 7))
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/tracks/featuring")
        #expect(sent.query == ["name": "Ann", "mbid": "m1", "deezer_id": "7"])
        #expect(list.total == 1)
    }

    @Test("a delete and a retry go to the track's own path, with the id encoded")
    func trackWrites() async throws {
        let deleted = StubTransport(status: 204, json: "")
        try await servers(deleted).library.deleteTrack(id: "t 1")
        #expect(deleted.requests.first?.method == "DELETE")
        #expect(deleted.requests.first?.path == "/v1/tracks/t%201")

        let retried = StubTransport(status: 202, json: "")
        try await servers(retried).library.retryDownload(trackID: "t1")
        #expect(retried.requests.first?.method == "POST")
        #expect(retried.requests.first?.path == "/v1/tracks/t1/retry")
    }

    @Test("a refusal becomes a failure the screen can word, and a 404 on delete is 'gone'")
    func refusals() async throws {
        let transport = StubTransport(status: 404, json: "{}")
        do {
            try await servers(transport).library.deleteTrack(id: "t1")
            Issue.record("expected a failure")
        } catch {
            #expect(error == .refused(.notFound))
            #expect(error.isGone)
        }
        let down = StubTransport(failing: URLError(.notConnectedToInternet))
        do {
            _ = try await servers(down).library.albums(PageRequest())
            Issue.record("expected a failure")
        } catch {
            #expect(error == .offline)
        }
        let slow = StubTransport(status: 504, json: "{}")
        do {
            _ = try await servers(slow).library.artists(PageRequest())
            Issue.record("expected a failure")
        } catch {
            #expect(error == .timedOut)
        }
        let garbled = StubTransport(json: "{\"items\":\"no\"}")
        do {
            _ = try await servers(garbled).library.albums(PageRequest())
            Issue.record("expected a failure")
        } catch {
            #expect(error == .unreadableReply)
        }
    }

    @Test("a new playlist sends its name and the Idempotency-Key header, and maps the reply")
    func createPlaylist() async throws {
        let transport = StubTransport(status: 201, json: Json.playlist(name: "Road"))

        let playlist = try await servers(transport).playlists.create(
            name: "Road", idempotencyKey: "key-1")

        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/playlists")
        #expect(sent.idempotencyKey == "key-1")
        #expect(sent.body == "{\"name\":\"Road\"}")
        #expect(
            playlist
                == Playlist(
                    id: "p1", name: "Road", trackCount: 2,
                    artworkURLs: [URL(string: "https://img.altune.test/a.jpg")!],
                    createdAt: Self.jan1, updatedAt: Self.jan1))
    }

    @Test("other calls carry no idempotency key, and two creates at once keep their own keys")
    func keyIsScoped() async throws {
        let transport = StubTransport(json: Json.playlist())
        let playlists = servers(transport).playlists
        async let one = playlists.create(name: "A", idempotencyKey: "ka")
        async let two = playlists.create(name: "B", idempotencyKey: "kb")
        _ = try await (one, two)
        _ = try await playlists.rename(id: "p1", to: "C")

        let byName = Dictionary(
            uniqueKeysWithValues: transport.requests.prefix(2).map { ($0.body, $0.idempotencyKey) })
        #expect(byName["{\"name\":\"A\"}"] == "ka")
        #expect(byName["{\"name\":\"B\"}"] == "kb")
        #expect(transport.requests[2].idempotencyKey == nil)
    }

    @Test("rename, delete, add and remove use the playlist's paths, adding and removing in batches")
    func playlistWrites() async throws {
        let transport = StubTransport { sent in
            switch (sent.method, sent.path) {
            case ("PATCH", _): return .json(200, Json.playlist(name: "Gym"))
            case ("DELETE", "/v1/playlists/p1"): return .json(204, "")
            case ("POST", _): return .json(200, "{\"added\":2,\"skipped\":1}")
            default: return .json(200, "{\"removed\":2}")
            }
        }
        let playlists = servers(transport).playlists

        _ = try await playlists.rename(id: "p1", to: "Gym")
        try await playlists.delete(id: "p1")
        let outcome = try await playlists.addTracks(["a", "b", "c"], to: "p1")
        let removed = try await playlists.removeTracks(["a", "b"], from: "p1")

        #expect(outcome == AddOutcome(added: 2, skipped: 1))
        #expect(removed == 2)
        let sent = transport.requests.map { "\($0.method) \($0.path) \($0.body)" }
        #expect(
            sent == [
                "PATCH /v1/playlists/p1 {\"name\":\"Gym\"}",
                "DELETE /v1/playlists/p1 ",
                "POST /v1/playlists/p1/tracks/batch {\"track_ids\":[\"a\",\"b\",\"c\"]}",
                "DELETE /v1/playlists/p1/tracks {\"track_ids\":[\"a\",\"b\"]}",
            ])
    }

    @Test("a playlist list asks for its sort, and a playlist page maps its tracks and length")
    func playlistReads() async throws {
        let list = StubTransport(json: "{\"items\":[\(Json.playlist())],\"total\":1}")
        let page = try await servers(list).playlists.list(
            PlaylistListRequest(sort: .alphabetical, offset: 50))
        #expect(list.requests.first?.query == ["sort": "az", "limit": "50", "offset": "50"])
        #expect(page.total == 1)

        let detail = StubTransport(
            json: """
                {"id":"p1","name":"Mix","track_count":1,"preview_artwork_urls":[],
                 "created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z",
                 "total_duration_seconds":245.5,"tracks":[\(Json.track())]}
                """)
        let loaded = try await servers(detail).playlists.detail(id: "p1")
        #expect(detail.requests.first?.path == "/v1/playlists/p1")
        #expect(loaded.totalDurationSeconds == 246)
        #expect(loaded.tracks.count == 1)
    }

    @Test("the backfill sends its offset only after the first page, and maps the page")
    func backfill() async throws {
        let transport = StubTransport(
            json: """
                {"scanned":100,"updated":4,"failed":0,"truncated":true,"next_offset":100}
                """)
        let maintenance = servers(transport).maintenance

        let first = try await maintenance.backfillFeatured(offset: 0)
        _ = try await maintenance.backfillFeatured(offset: 100)

        #expect(transport.requests[0].method == "POST")
        #expect(transport.requests[0].path == "/v1/tracks/featured-backfill")
        #expect(transport.requests[0].query.isEmpty)
        #expect(transport.requests[1].query == ["offset": "100"])
        #expect(first == BackfillPage(scanned: 100, updated: 4, truncated: true, nextOffset: 100))
    }

    @Test("clearing the history is a DELETE of the search history")
    func clearHistory() async throws {
        let transport = StubTransport(status: 204, json: "")
        try await servers(transport).maintenance.clearSearchHistory()
        #expect(transport.requests.first?.method == "DELETE")
        #expect(transport.requests.first?.path == "/v1/discovery/search-history")
    }
}

extension OpenAPIServersTests {
    fileprivate static let jan1 = Date(timeIntervalSince1970: 1_767_225_600)

    @Test("a track row keeps the date added, the album artist and the album and artist keys")
    func trackLinksAndDates() async throws {
        let transport = StubTransport(
            json: Json.tracks([
                """
                {"id":"t9","title":"Song","artist":"Ada","identity_key":"k","album":"Dawn",
                 "album_artist":"Various Artists","album_identity_key":"alb/1",
                 "artist_identity_key":"art 1","duration_seconds":10,
                 "added_at":"2026-03-05T12:00:00Z","acquisition_status":"ready"}
                """
            ]))

        let page = try await servers(transport).library.tracks(in: .all, PageRequest())

        let track = try #require(page.items.first)
        #expect(track.addedAt == Date(timeIntervalSince1970: 1_772_712_000))
        #expect(track.albumArtist == "Various Artists")
        #expect(
            track.albumLink
                == GroupLink(identityKey: "alb/1", title: "Dawn", subtitle: "Various Artists"))
        #expect(track.artistLink == GroupLink(identityKey: "art 1", title: "Ada"))
    }

    @Test("the file facts of a song come from its status, and none when the server sent none")
    func facts() async throws {
        let withFacts = StubTransport(
            json: """
                {"id":"t1","acquisition_status":"ready","server_facts":
                 {"completed_at":"2026-03-06T08:00:00Z","elapsed_ms":9000,"measured_seconds":214.6,
                  "target_seconds":215,"source_codec":"opus","source_kbps":160,"stored_bytes":4250000}}
                """)
        let found = try await servers(withFacts).library.facts(trackID: "t1")
        #expect(withFacts.requests.first?.method == "GET")
        #expect(withFacts.requests.first?.path == "/v1/tracks/t1/status")
        #expect(
            found
                == TrackFacts(
                    completedAt: Date(timeIntervalSince1970: 1_772_784_000),
                    measuredSeconds: 214.6, targetSeconds: 215, codec: "opus", kbps: 160,
                    storedBytes: 4_250_000))

        let without = StubTransport(json: "{\"id\":\"t1\",\"acquisition_status\":\"pending\"}")
        #expect(try await servers(without).library.facts(trackID: "t1") == nil)
    }
}
