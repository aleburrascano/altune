import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite("Favourites are added and removed through the favourites API", .timeLimit(.minutes(1)))
struct OpenAPIFavoritesServerTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test("adding and removing a favourite send the same body")
    func favouritesChange() async throws {
        let transport = StubTransport { sent in
            sent.method == "PUT"
                ? .wire(200, WireBody.favorite(key: "fav-1", title: "Song"))
                : .empty(204)
        }
        let ref = FavoriteRef(
            kind: .track, title: "Song", subtitle: nil,
            imageURL: URL(string: "https://img.altune.test/1.jpg"))

        _ = try await servers(transport).favorites.add(ref)
        try await servers(transport).favorites.remove(ref)

        let sent = transport.requests
        #expect(sent.map(\.method) == ["PUT", "DELETE"])
        #expect(sent.map(\.path) == ["/v1/discovery/favorites", "/v1/discovery/favorites"])
        let body = try #require(
            try JSONSerialization.jsonObject(with: Data(sent[0].body.utf8)) as? [String: String])
        #expect(
            body == [
                "kind": "track", "title": "Song", "subtitle": "",
                "image_url": "https://img.altune.test/1.jpg",
            ])
        #expect(sent[0].body == sent[1].body)
    }

    @Test("a favourite the server cannot store is a failure")
    func favouriteRefused() async {
        let transport = StubTransport(refusing: 500)

        let result = await #expect(throws: RequestFailure.self) {
            try await servers(transport).favorites.add(
                FavoriteRef(kind: .track, title: "Song", subtitle: nil, imageURL: nil))
        }

        #expect(result == .refused(.server))
    }

    @Test("a favourite the server refuses as a conflict means the favourites are full")
    func favouritesFull() async throws {
        let transport = StubTransport(refusing: 409)

        let outcome = try await servers(transport).favorites.add(
            FavoriteRef(kind: .track, title: "Song", subtitle: nil, imageURL: nil))

        #expect(outcome == .full)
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
}
