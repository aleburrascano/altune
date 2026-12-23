import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite("The adapters spell each kind and confidence as the API does", .timeLimit(.minutes(1)))
struct WireSpellingTests {

    @Test("each kind the API names becomes the hit's kind and favourite section")
    func kindsIn() async throws {
        let kinds: [Schema.ResultKindName] = [.artist, .album, .track, .playlist, .unknown]
        let transport = StubTransport(
            wire: WireBody.favorites(
                kinds.enumerated().map { index, kind in
                    WireBody.favorite(key: "k\(index)", title: "T") { $0.kind = kind }
                }))

        let list = try await Rig.liveServers(transport).collection.favorites.list()

        let shown: [(HitKind, FavoriteSection?)] = [
            (.artist, .artist), (.album, .album), (.track, .track), (.playlist, .playlist),
            (.other, nil),
        ]
        let entries = shown.enumerated().map { entry in
            FavoriteEntry(
                key: FavoriteKey("k\(entry.offset)"),
                ref: FavoriteRef(kind: entry.element.0, title: "T") {
                    $0.section = entry.element.1
                })
        }
        #expect(list == FavoriteList(entries: entries, total: 5))
    }

    @Test("a search asks for each kind by the API's name, and other as unknown")
    func kindsOut() async throws {
        let transport = StubTransport(wire: WireBody.page([]))

        _ = try await Rig.liveServers(transport).catalog.search.search(
            SearchRequest(query: "daft", limit: 20) {
                $0.offset = 20
                $0.searchID = "s1"
                $0.kinds = [.track, .album, .artist, .playlist, .other]
            })

        let sent = try #require(transport.requests.first)
        #expect(sent.query["kinds"] == "track,album,artist,playlist,unknown")
    }

    @Test(
        "a favourite is sent under its section's name",
        arguments: [
            (FavoriteSection.artist, "artist"), (.album, "album"), (.track, "track"),
            (.playlist, "playlist"),
        ])
    func sectionOut(section: FavoriteSection, name: String) async throws {
        let transport = StubTransport { _ in .empty(204) }
        let ref = FavoriteRef(kind: .other, title: "T") { $0.section = section }

        try await Rig.liveServers(transport).collection.favorites.remove(ref)

        let body = try #require(transport.requests.first?.body)
        let sent = try JSONSerialization.jsonObject(with: Data(body.utf8)) as? [String: String]
        #expect(sent?["kind"] == name)
    }

    @Test("each confidence the API names becomes the same confidence on the hit")
    func confidenceIn() async throws {
        let transport = StubTransport(
            wire: WireBody.page([
                WireBody.hit(id: "1") { $0.confidence = .low },
                WireBody.hit(id: "2") { $0.confidence = .medium },
                WireBody.hit(id: "3") { $0.confidence = .high },
            ]))

        let page = try await Rig.liveServers(transport).catalog.search.search(
            SearchRequest(query: "daft", limit: 20))

        #expect(page.results.map(\.confidence) == [.low, .medium, .high])
    }
}
