import AltuneSearch
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct FavoriteSourceWireTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test("a favourite sends its provider and external id, and an unknown provider sends neither")
    func favouriteSendsSource() async throws {
        let transport = StubTransport { _ in
            .wire(200, WireBody.favorite(kind: .album, key: "k", title: "A"))
        }
        let known = FavoriteRef(
            kind: .album, title: "A", subtitle: nil, imageURL: nil,
            source: HitSource(provider: "deezer", externalID: "42"))
        let unknown = FavoriteRef(
            kind: .album, title: "A", subtitle: nil, imageURL: nil,
            source: HitSource(provider: "unknown", externalID: "42"))

        _ = try await servers(transport).favorites.add(known)
        _ = try await servers(transport).favorites.add(unknown)

        let bodies = try transport.requests.map {
            try #require(
                try JSONSerialization.jsonObject(with: Data($0.body.utf8)) as? [String: String])
        }
        #expect(bodies[0]["provider"] == "deezer")
        #expect(bodies[0]["external_id"] == "42")
        #expect(bodies[1]["provider"] == nil)
        #expect(bodies[1]["external_id"] == nil)
    }

    @Test("a playlist hit is sent as kind playlist when favourited")
    func playlistHitAdd() async throws {
        let transport = StubTransport { _ in
            .wire(200, WireBody.favorite(kind: .playlist, key: "k", title: "Mix"))
        }
        let ref = FavoriteRef(kind: .playlist, title: "Mix", subtitle: nil, imageURL: nil)

        _ = try await servers(transport).favorites.add(ref)

        let body = try #require(transport.requests.first?.body)
        let sent = try #require(
            try JSONSerialization.jsonObject(with: Data(body.utf8)) as? [String: String])
        #expect(sent["kind"] == "playlist")
    }

    @Test("a playlist is removed under its own kind")
    func playlistKind() async throws {
        let transport = StubTransport { _ in .empty(204) }
        let entry = FavoriteEntry(
            key: "k",
            ref: FavoriteRef(
                kind: .other, title: "Mix", subtitle: nil, imageURL: nil, section: .playlist))

        try await servers(transport).favorites.remove(entry.ref)

        let body = try #require(transport.requests.first?.body)
        let sent = try #require(
            try JSONSerialization.jsonObject(with: Data(body.utf8)) as? [String: String])
        #expect(sent["kind"] == "playlist")
    }

    @Test("a listed favourite keeps its source, and one with an unknown provider has none")
    func favouritesListSources() async throws {
        let body = WireBody.encoded(
            WireBody.favorites([
                WireBody.favorite(
                    kind: .album, key: "k1", title: "A", provider: .deezer, externalID: "42"),
                WireBody.favorite(kind: .playlist, key: "k2", title: "P"),
                WireBody.favorite(
                    kind: .track, key: "k3", title: "T", provider: .itunes, externalID: "7"),
            ]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing("provider", "itunes", with: "zzz", in: body))

        let list = try await servers(transport).favorites.list()

        #expect(list.entries[0].source == HitSource(provider: "deezer", externalID: "42"))
        #expect(list.entries[1].section == .playlist)
        #expect(list.entries[2].source == nil)
    }
}

extension FavoriteSourceWireTests {
    @Test(
        "a picture link is kept only when it is an http or https link with a host",
        arguments: Seeded.links(seed: 4481, count: 60)
    )
    func onlyWebLinksAreKept(link: Link) async throws {
        let transport = StubTransport(
            wire: WireBody.favorites([
                WireBody.favorite(kind: .album, key: "k", title: "A", imageURL: link.text)
            ]))

        let list = try await servers(transport).favorites.list()

        let entry = try #require(list.entries.first)
        #expect((entry.imageURL != nil) == link.isWebLink)
    }
}
