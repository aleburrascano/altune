import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct OpenAPISearchServerTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport, token: String? = "tok-1") -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: token))
    }

    private func firstPage(
        _ transport: StubTransport,
        _ request: SearchRequest = SearchRequest(query: "daft", limit: 20)
    ) async throws -> SearchPage {
        try await servers(transport).search.search(request)
    }

    @Test("a search sends the query, the page size and no history flag, with the token")
    func searchRequest() async throws {
        let transport = StubTransport(wire: WireBody.page([]))

        _ = try await firstPage(transport)

        let sent = try #require(transport.requests.first)
        #expect(sent.method == "GET")
        #expect(sent.path == "/v1/discovery/search")
        #expect(sent.query == ["q": "daft", "limit": "20", "save_history": "false"])
        #expect(sent.authorization == "Bearer tok-1")
    }

    @Test("a later page sends its offset, search id and kinds")
    func searchLaterPage() async throws {
        let transport = StubTransport(wire: WireBody.page([]))

        _ = try await firstPage(
            transport,
            SearchRequest(
                query: "daft", offset: 20, limit: 20, searchID: "s1", kinds: [.track, .album])
        )

        let sent = try #require(transport.requests.first)
        #expect(sent.query["offset"] == "20")
        #expect(sent.query["search_id"] == "s1")
        #expect(sent.query["kinds"] == "track,album")
    }

    @Test("a query with spaces and symbols reaches the server whole")
    func queryEncoding() async throws {
        let transport = StubTransport(wire: WireBody.page([]))

        _ = try await firstPage(transport, SearchRequest(query: "mötley crüe & co", limit: 20))

        #expect(transport.requests.first?.query["q"] == "mötley crüe & co")
    }

    @Test("without a token the request goes out without one and the server decides")
    func noToken() async throws {
        let transport = StubTransport(wire: WireBody.page([]))

        _ = try await servers(transport, token: nil).search.search(
            SearchRequest(query: "daft", limit: 20))

        #expect(transport.requests.first?.authorization == nil)
    }

    @Test("a result carries what the server said about ownership, and nothing else")
    func ownership() async throws {
        let owned = WireBody.hit(
            id: "1",
            extras: Schema.ExtrasDTO(
                album: "Discovery", duration: 245, explicit: false,
                featuredArtists: [.init(name: "Romanthony", role: .featured)],
                ownedAcquisitionStatus: .ready, ownedTrackId: "u1",
                previewUrl: "https://preview.altune.test/1.mp3", trackNumber: 3, year: 2001))
        let plain = WireBody.hit(id: "2")
        let album = WireBody.hit(
            kind: .album, id: "3", extras: Schema.ExtrasDTO(ownedCount: 4, trackCount: 14))
        let transport = StubTransport(wire: WireBody.page([owned, plain, album]))

        let page = try await firstPage(transport)

        let hits = page.results
        #expect(hits[0].ownership == Ownership(trackID: "u1", status: .ready))
        #expect(hits[0].durationSeconds == 245)
        #expect(hits[0].featuredArtists == ["Romanthony"])
        #expect(hits[0].previewURL == URL(string: "https://preview.altune.test/1.mp3"))
        #expect(hits[0].identityKey == "identity-1")
        #expect(hits[0].sources == [HitSource(provider: "deezer", externalID: "1")])
        #expect(hits[1].ownership == nil)
        #expect(hits[2].ownedCount == 4)
        #expect(hits[2].libraryCountText == "4 of 14 in your library")
    }

    @Test("the server's sections, top result and order are kept as sent")
    func sections() async throws {
        let tracks = [WireBody.hit(id: "1"), WireBody.hit(id: "2")]
        let albums = [WireBody.hit(kind: .album, id: "3")]
        let transport = StubTransport(
            wire: WireBody.page(
                tracks + albums,
                sections: [
                    WireBody.section(kind: .album, items: albums, hasMore: true),
                    WireBody.section(kind: .track, items: tracks),
                ],
                top: WireBody.hit(kind: .album, id: "3")))

        let page = try await firstPage(transport)

        #expect(page.sections.map(\.kind) == [.album, .track])
        #expect(page.sections.map(\.hasMore) == [true, false])
        #expect(page.topResult?.kind == .album)
        #expect(page.results.map(\.title).count == 3)
    }

    @Test("a result kind the app does not know is a plain row with no detail page")
    func unknownKind() async throws {
        let body = WireBody.encoded(
            WireBody.page([
                WireBody.hit(kind: .artist, id: "1"),
                WireBody.hit(kind: .playlist, id: "2"),
                WireBody.hit(kind: .unknown, id: "3"),
            ]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing("kind", "artist", with: "podcast", in: body))

        let page = try await firstPage(transport)

        #expect(page.results.map(\.kind) == [.other, .playlist, .other])
        #expect(page.results.compactMap { DetailTarget(hit: $0) }.isEmpty)
    }

    @Test("a section of a kind the app does not know becomes more results")
    func unknownSectionKind() async throws {
        let item = WireBody.hit(kind: .artist, id: "1")
        let body = WireBody.encoded(
            WireBody.page([item], sections: [WireBody.section(kind: .artist, items: [item])]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing("kind", "artist", with: "podcast", in: body))

        let page = try await firstPage(transport)

        #expect(page.sections.map(\.kind) == [.other])
        #expect(page.sections.first?.kind.pluralTitle == "More results")
    }

    @Test("a source from a provider the app does not know is dropped, and the hit is a plain row")
    func unknownProvider() async throws {
        let body = WireBody.encoded(WireBody.page([WireBody.hit(provider: .deezer, id: "1")]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing("provider", "deezer", with: "napster2", in: body))

        let page = try await firstPage(transport)

        #expect(page.results.first?.sources == [])
        #expect(page.results.compactMap { DetailTarget(hit: $0) }.isEmpty)
    }

    @Test("an owned hit with a status the app does not know reads as in the library")
    func unknownAcquisitionStatus() async throws {
        let extras = Schema.ExtrasDTO(ownedAcquisitionStatus: .ready, ownedTrackId: "u1")
        let body = WireBody.encoded(WireBody.page([WireBody.hit(extras: extras)]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing(
                "owned_acquisition_status", "ready", with: "archived", in: body))

        let page = try await firstPage(transport)

        let hit = try #require(page.results.first)
        #expect(hit.ownership == Ownership(trackID: "u1", status: .unknown))
        #expect(hit.saveState == .unknown)
        #expect(hit.saveState.text == "In library")
        #expect(!hit.saveState.isActionable)
    }

    @Test("a value the app does not know in a field it never shows does not fail the reply")
    func unknownValuesElsewhere() async throws {
        let extras = Schema.ExtrasDTO(
            artworkPath: .provider, featuredArtists: [.init(name: "X", role: .featured)],
            recordType: .single, resolutionTier: .isrc, source: .library)
        var body = WireBody.encoded(WireBody.page([WireBody.hit(extras: extras)]))
        for (field, known, unknown) in [
            ("artwork_path", "provider", "holographic"), ("record_type", "single", "mixtape"),
            ("resolution_tier", "isrc", "vibes"), ("source", "library", "cloud"),
            ("role", "featured", "remixer"), ("confidence", "high", "certain"),
        ] {
            body = UnknownWireValue.replacing(field, known, with: unknown, in: body)
        }
        let transport = StubTransport(json: body)

        let page = try await firstPage(transport)

        #expect(page.results.count == 1)
        #expect(page.results.first?.featuredArtists == ["X"])
    }

    @Test("the reply is left alone when every value is known")
    func knownValuesAreUntouched() async throws {
        let transport = StubTransport(wire: WireBody.page([WireBody.hit(kind: .album, id: "1")]))

        let page = try await firstPage(transport)

        #expect(page.results.first?.kind == .album)
    }

}

extension OpenAPISearchServerTests {
    @Test("an unknown suggestion kind reads as a plain search")
    func suggestions() async throws {
        let body = WireBody.encoded(
            Schema.SuggestResponse(suggestions: [
                .init(kind: .artist, popularity: 9, text: "daft punk"),
                .init(kind: .album, popularity: 1, text: "daft club"),
            ]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing("kind", "album", with: "event", in: body))

        let found = try await servers(transport).search.suggest("daf")

        #expect(found.map(\.kind) == [.artist, .query])
        #expect(found.map(\.kind.label) == ["Artist", "Search"])
        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/discovery/suggest")
        #expect(sent.query == ["q": "daf", "limit": "8"])
    }

    @Test("the recent searches are read, recorded and cleared")
    func history() async throws {
        let transport = StubTransport { sent in
            switch sent.method {
            case "GET":
                return .wire(200, WireBody.history(["daft"]))
            default:
                return .empty(204)
            }
        }
        let server = servers(transport).search

        let entries = try await server.history()
        try await server.record(query: "daft punk")
        try await server.clearHistory()

        #expect(entries == [HistoryEntry(query: "daft")])
        let sent = transport.requests
        #expect(sent.map(\.method) == ["GET", "POST", "DELETE"])
        #expect(sent.map(\.path) == Array(repeating: "/v1/discovery/search-history", count: 3))
        #expect(sent[0].query == ["limit": "20"])
        let sentBody = try JSONSerialization.jsonObject(with: Data(sent[1].body.utf8))
        #expect(sentBody as? [String: String] == ["query": "daft punk"])
    }

    @Test("unreleased hits come with their artist, versions and link")
    func unreleased() async throws {
        let transport = StubTransport(
            wire: WireBody.unreleasedSearch([WireBody.unreleasedFound()]))

        let hits = try await servers(transport).search.unreleased(matching: "daft")

        #expect(hits.first?.artistName == "Daft Punk")
        #expect(hits.first?.versions.count == 2)
        #expect(hits.first?.openURL == URL(string: "https://open.test/leak"))
        #expect(hits.first?.offStreaming == true)
        #expect(transport.requests.first?.method == "GET")
        #expect(transport.requests.first?.path == "/v1/discovery/unreleased/search")
        #expect(transport.requests.first?.query == ["q": "daft"])
    }

    @Test(
        "a link that is not an http or https web address is dropped",
        arguments: ["javascript:alert(1)", "ftp://open.test/leak"]
    )
    func unreleasedLinkIsWebOnly(link: String) async throws {
        let transport = StubTransport(
            wire: WireBody.unreleasedSearch([WireBody.unreleasedFound(openURL: link)]))

        let hits = try await servers(transport).search.unreleased(matching: "daft")

        #expect(hits.first?.openURL == nil)
    }

    @Test(
        "a status the server refuses with becomes the failure a screen can word",
        arguments: [
            (400, RequestFailure.refused(.rejected)),
            (401, .refused(.unauthorized)),
            (403, .refused(.unauthorized)),
            (404, .refused(.notFound)),
            (408, .refused(.timeout)),
            (409, .refused(.conflict)),
            (429, .refused(.rateLimited)),
            (500, .refused(.server)),
            (502, .refused(.server)),
            (503, .refused(.server)),
            (504, .timedOut),
        ]
    )
    func refusals(status: Int, failure: RequestFailure) async {
        let body = WireBody.encoded(WireBody.problem(status: status))
        let transport = StubTransport(
            status: status,
            json: UnknownWireValue.replacing("code", "internal", with: "brand.new_code", in: body))

        let result = await #expect(throws: RequestFailure.self) { try await firstPage(transport) }

        #expect(result == failure)
    }

    @Test("a refusal with no body is still a refusal")
    func refusalWithoutBody() async {
        let transport = StubTransport(emptyReply: 503)

        let result = await #expect(throws: RequestFailure.self) { try await firstPage(transport) }

        #expect(result == .refused(.server))
    }

    @Test("a refusal is never mistaken for a success, even when its body looks like one")
    func refusalWithResultsBody() async {
        let transport = StubTransport(status: 500, wire: WireBody.page([WireBody.hit()]))

        let result = await #expect(throws: RequestFailure.self) { try await firstPage(transport) }

        #expect(result == .refused(.server))
    }

    @Test(
        "a connection that fails is worded by what went wrong",
        arguments: [
            (URLError(.timedOut), RequestFailure.timedOut),
            (URLError(.notConnectedToInternet), .offline),
            (URLError(.networkConnectionLost), .offline),
            (URLError(.cannotFindHost), .offline),
            (URLError(.cancelled), .cancelled),
        ]
    )
    func transportFailures(error: URLError, failure: RequestFailure) async {
        let transport = StubTransport(failing: error)

        let result = await #expect(throws: RequestFailure.self) { try await firstPage(transport) }

        #expect(result == failure)
    }

    @Test("a cancelled task is a cancelled search, not a failure to show")
    func taskCancelled() async {
        let transport = StubTransport(failing: CancellationError())

        let result = await #expect(throws: RequestFailure.self) { try await firstPage(transport) }

        #expect(result == .cancelled)
    }

    @Test(
        "a reply the app cannot read is said to be unreadable, not empty",
        arguments: [
            "not json",
            "{}",
            "[]",
            "{\"query\":\"daft\"}",
            "{\"results\":\"nope\"}",
        ]
    )
    func unreadable(json: String) async {
        let transport = StubTransport(json: json)

        let result = await #expect(throws: RequestFailure.self) { try await firstPage(transport) }

        #expect(result == .unreadableReply)
    }

    @Test("a success with no body is unreadable")
    func successWithoutBody() async {
        let transport = StubTransport(emptyReply: 200)

        let result = await #expect(throws: RequestFailure.self) { try await firstPage(transport) }

        #expect(result == .unreadableReply)
    }
}

extension OpenAPISearchServerTests {
    @Test("an empty search id from the server is no search id")
    func emptySearchID() async throws {
        let page = try await firstPage(StubTransport(wire: WireBody.page([], searchID: "")))

        #expect(page.searchID == nil)
    }
}
