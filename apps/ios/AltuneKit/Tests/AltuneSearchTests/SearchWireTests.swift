import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "A search page keeps the server's sections and order, and empty text is no text",
    .timeLimit(.minutes(1)))
struct SearchWireTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    private func firstPage(_ transport: StubTransport) async throws -> SearchPage {
        try await servers(transport).catalog.search.search(SearchRequest(query: "daft", limit: 20))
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

        let album = MappedHit.plain(.album, id: "3")
        let songs = [MappedHit.plain(id: "1"), MappedHit.plain(id: "2")]
        #expect(
            page.sections == [
                HitSection(kind: .album, hasMore: true, items: [album]),
                HitSection(kind: .track, hasMore: false, items: songs),
            ])
        #expect(page.topResult == album)
        #expect(page.results == songs + [album])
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
    }

    @Test("empty text the server sends is no text: a corrected or original query, or a subtitle")
    func emptyTextIsNone() async throws {
        var wire = WireBody.page([WireBody.hit(id: "1")])
        wire.correctedQuery = "daft punk"
        wire.originalQuery = ""
        wire.results[0].subtitle = ""
        let transport = StubTransport(wire: wire)

        let page = try await firstPage(transport)

        #expect(
            page
                == SearchPage(query: "daft") {
                    $0.searchID = "s1"
                    $0.correctedQuery = "daft punk"
                    $0.results = [
                        Hit(kind: .track, title: "One More Time") {
                            $0.imageURL = URL(string: "https://img.altune.test/1.jpg")
                            $0.identityKey = "identity-1"
                            $0.favoriteKey = "fav-1"
                            $0.sources = [HitSource(provider: "deezer", externalID: "1")]
                            $0.resultSignature = "sig"
                            $0.confidence = .high
                        }
                    ]
                })
    }

    @Test("an empty corrected query from the server is no correction")
    func emptyCorrectedQueryIsNone() async throws {
        var wire = WireBody.page([WireBody.hit(id: "1")])
        wire.correctedQuery = ""
        wire.originalQuery = "daft punk"
        let transport = StubTransport(wire: wire)

        let page = try await firstPage(transport)

        #expect(
            page
                == SearchPage(query: "daft") {
                    $0.searchID = "s1"
                    $0.originalQuery = "daft punk"
                    $0.results = [MappedHit.plain(id: "1")]
                })
    }

    @Test("an empty search id from the server is no search id")
    func emptySearchID() async throws {
        let page = try await firstPage(StubTransport(wire: WireBody.page([], searchID: "")))

        #expect(page.searchID == nil)
    }

    @Test("an unknown suggestion kind reads as a plain search")
    func suggestions() async throws {
        let body = WireBody.encoded(
            Schema.SuggestResponse(suggestions: [
                .init(kind: .artist, popularity: 9, text: "daft punk"),
                .init(kind: .album, popularity: 1, text: "daft club"),
            ]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing("kind", "album", with: "event", in: body))

        let found = try await servers(transport).catalog.search.suggest("daf")

        #expect(found.map(\.kind) == [.artist, .query])
    }
}
