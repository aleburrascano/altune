import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "Searches, suggestions, recent searches and unreleased songs reach the search API",
    .timeLimit(.minutes(1)))
struct OpenAPISearchServerTests {

    @Test("a search sends only the query to the find route, with the token")
    func searchRequest() async throws {
        let transport = StubTransport(wire: WireBody.find())

        _ = try? await Rig.readFirstPage(transport)

        let sent = try #require(transport.requests.first)
        #expect(sent.method == "GET")
        #expect(sent.path == "/v1/search")
        #expect(sent.query == ["q": "daft"])
        #expect(sent.authorization == "Bearer tok-1")
    }

    @Test("a search's offset, search id and kinds stay on the phone")
    func searchKeepsPagingAndKinds() async throws {
        let transport = StubTransport(wire: WireBody.find())

        _ = try? await Rig.readFirstPage(
            transport,
            SearchRequest(query: "daft", limit: 20) {
                $0.offset = 20
                $0.searchID = "s1"
                $0.kinds = [.track, .album]
            }
        )

        let sent = try #require(transport.requests.first)
        #expect(sent.path == "/v1/search")
        #expect(sent.query == ["q": "daft"])
    }

    @Test("a query with spaces and symbols reaches the server whole")
    func queryEncoding() async throws {
        let transport = StubTransport(wire: WireBody.find())

        _ = try await Rig.readFirstPage(
            transport, SearchRequest(query: "mötley crüe & co", limit: 20))

        #expect(transport.requests.first?.query["q"] == "mötley crüe & co")
    }

    @Test("without a token the request goes out without one and the server decides")
    func noToken() async throws {
        let transport = StubTransport(wire: WireBody.find())

        _ = try await Rig.liveServers(transport, token: nil).catalog.search.search(
            SearchRequest(query: "daft", limit: 20))

        #expect(transport.requests.first?.authorization == nil)
    }

    @Test("the top result and the sections become hits with their keys, source, facts and owner")
    func findMapping() async throws {
        let song = WireBody.found(id: "queen-song") {
            $0.title = "Bohemian Rhapsody"
            $0.artists = ["Queen"]
            $0.album = "A Night at the Opera"
            $0.year = 1975
            $0.durationSeconds = 354
            $0.owned = .init(status: .ready, trackId: "u1")
        }
        let album = WireBody.found(kind: .album, id: "MPREb_x") { $0.title = "DAMN." }
        let artist = WireBody.found(kind: .artist, id: "UCq") {
            $0.title = "Queen"
            $0.artists = []
        }
        let transport = StubTransport(
            wire: WireBody.find(
                top: song,
                [
                    WireBody.foundSection(kind: .album, items: [album], hasMore: true),
                    WireBody.foundSection(kind: .artist, items: [artist]),
                ],
                searchID: "s-1"))

        let page = try? await Rig.readFirstPage(transport)

        let top = Hit(kind: .track, title: "Bohemian Rhapsody") {
            $0.subtitle = "Queen"
            $0.imageURL = URL(string: "https://img.altune.test/queen-song.jpg")
            $0.identityKey = "identity-queen-song"
            $0.favoriteKey = "fav-queen-song"
            $0.sources = [HitSource(provider: "youtube", externalID: "queen-song")]
            $0.year = 1975
            $0.durationSeconds = 354
            $0.explicit = false
            $0.album = "A Night at the Opera"
            $0.ownership = Ownership(trackID: "u1", status: .ready)
        }
        let albumHit = Hit(kind: .album, title: "DAMN.") {
            $0.subtitle = "Daft Punk"
            $0.imageURL = URL(string: "https://img.altune.test/MPREb_x.jpg")
            $0.identityKey = "identity-MPREb_x"
            $0.favoriteKey = "fav-MPREb_x"
            $0.sources = [HitSource(provider: "youtube", externalID: "MPREb_x")]
            $0.explicit = false
        }
        let artistHit = Hit(kind: .artist, title: "Queen") {
            $0.imageURL = URL(string: "https://img.altune.test/UCq.jpg")
            $0.identityKey = "identity-UCq"
            $0.favoriteKey = "fav-UCq"
            $0.sources = [HitSource(provider: "youtube", externalID: "UCq")]
            $0.explicit = false
        }
        #expect(page?.topResult == top)
        #expect(
            page?.sections == [
                HitSection(kind: .album, hasMore: true, items: [albumHit]),
                HitSection(kind: .artist, hasMore: false, items: [artistHit]),
            ])
        #expect(page?.results == [top, albumHit, artistHit])
        #expect(page?.searchID == "s-1")
        #expect(page?.hasMore == false)
    }

    @Test("a search for chosen kinds keeps only their sections, and the top result of those kinds")
    func findKeepsAskedKinds() async throws {
        let song = WireBody.found(id: "1")
        let album = WireBody.found(kind: .album, id: "2")
        let artist = WireBody.found(kind: .artist, id: "3")
        let transport = StubTransport(
            wire: WireBody.find(
                top: song,
                [
                    WireBody.foundSection(kind: .album, items: [album]),
                    WireBody.foundSection(kind: .artist, items: [artist]),
                ]))

        let page = try? await Rig.readFirstPage(
            transport, SearchRequest(query: "daft", limit: 20) { $0.kinds = [.album] })

        #expect(page?.topResult == nil)
        #expect(
            page?.sections
                == [HitSection(kind: .album, hasMore: false, items: [MappedHit.found(.album, id: "2")])]
        )
        #expect(page?.results == [MappedHit.found(.album, id: "2")])
    }

}

extension OpenAPISearchServerTests {
    @Test("suggestions are asked for with the typed text, at most 8")
    func suggestionRequest() async throws {
        let transport = StubTransport(wire: Schema.SuggestResponse(suggestions: []))

        _ = try await Rig.liveServers(transport).catalog.search.suggest("daf")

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
        let server = Rig.liveServers(transport).catalog.search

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

        let hits = try await Rig.liveServers(transport).catalog.search.unreleased(matching: "daft")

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
