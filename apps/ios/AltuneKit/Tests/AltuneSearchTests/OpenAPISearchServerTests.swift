import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "Searches, suggestions, recent searches and unreleased songs reach the search API",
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
        try await servers(transport).catalog.search.search(request)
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
            SearchRequest(query: "daft", limit: 20) {
                $0.offset = 20
                $0.searchID = "s1"
                $0.kinds = [.track, .album]
            }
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

        _ = try await servers(transport, token: nil).catalog.search.search(
            SearchRequest(query: "daft", limit: 20))

        #expect(transport.requests.first?.authorization == nil)
    }

}

extension OpenAPISearchServerTests {
    @Test("suggestions are asked for with the typed text, at most 8")
    func suggestionRequest() async throws {
        let transport = StubTransport(wire: Schema.SuggestResponse(suggestions: []))

        _ = try await servers(transport).catalog.search.suggest("daf")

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
        let server = servers(transport).catalog.search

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

        let hits = try await servers(transport).catalog.search.unreleased(matching: "daft")

        #expect(
            hits == [
                UnreleasedHit(identityKey: "leak-1", title: "Leak") {
                    $0.artistName = "Daft Punk"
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
            ])
        #expect(transport.requests.first?.method == "GET")
        #expect(transport.requests.first?.path == "/v1/discovery/unreleased/search")
        #expect(transport.requests.first?.query == ["q": "daft"])
    }
}
