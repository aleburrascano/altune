import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "Searches, recent searches and unreleased songs reach the search API, and refusals are worded",
    .timeLimit(.minutes(1)))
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

        #expect(
            hits == [
                UnreleasedHit(
                    identityKey: "leak-1", title: "Leak", artistName: "Daft Punk",
                    releaseDate: "2027-01-01", quality: "Lossless",
                    versions: [
                        UnreleasedVersion(title: "v1"),
                        UnreleasedVersion(title: "v2", label: "Snippet", quality: "Low"),
                    ],
                    openURL: URL(string: "https://open.test/leak"), openHost: "open.test",
                    offStreaming: true, bestVersionTitle: "Leak")
            ])
        #expect(transport.requests.first?.method == "GET")
        #expect(transport.requests.first?.path == "/v1/discovery/unreleased/search")
        #expect(transport.requests.first?.query == ["q": "daft"])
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
