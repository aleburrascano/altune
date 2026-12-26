import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite("The adapters spell each kind as the API does", .timeLimit(.minutes(1)))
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

    @Test("a search for chosen kinds keeps each section the API names by that kind")
    func kindsKept() async throws {
        let kinds: [Schema.ResultKindName] = [.track, .album, .artist, .playlist, .unknown]
        let transport = StubTransport(
            wire: WireBody.find(
                kinds.enumerated().map { index, kind in
                    let item = WireBody.found(kind: kind, id: "\(index)")
                    return WireBody.foundSection(kind: kind, items: [item])
                }))

        let page = try? await Rig.liveServers(transport).catalog.search.search(
            SearchRequest(query: "daft", limit: 20) {
                $0.kinds = [.track, .album, .artist, .playlist, .other]
            })

        #expect(page?.sections.map(\.kind) == [.track, .album, .artist, .playlist, .other])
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
}
