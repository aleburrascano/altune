import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "Every call's error becomes a request failure, and an unserved read its own answer",
    .timeLimit(.minutes(1)))
struct SearchAPITests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")
    private let source = HitSource(provider: "deezer", externalID: "9")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    private func firstPage(_ transport: StubTransport) async throws -> SearchPage {
        try await servers(transport).catalog.search.search(SearchRequest(query: "daft", limit: 20))
    }

    @Test("a status the server refuses with, whatever its problem code, is a refusal")
    func refusal() async {
        let body = WireBody.encoded(WireBody.problem(status: 429))
        let transport = StubTransport(
            status: 429,
            json: UnknownWireValue.replacing("code", "internal", with: "brand.new_code", in: body))

        let result = await #expect(throws: RequestFailure.self) { try await firstPage(transport) }

        #expect(result == .refused(.rateLimited))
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

    @Test("a detail call that is refused is a failure of the kind the status says")
    func detailRefusal() async {
        let transport = StubTransport(refusing: 500)

        let result = await #expect(throws: RequestFailure.self) {
            try await servers(transport).catalog.detail.artistContent(of: source)
        }

        #expect(result == .refused(.server))
    }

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
}
