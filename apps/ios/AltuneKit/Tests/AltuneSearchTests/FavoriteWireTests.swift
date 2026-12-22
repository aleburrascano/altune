import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite("Listed favourites keep their key, kind, source and web picture", .timeLimit(.minutes(1)))
struct FavoriteWireTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test("favourites are listed, and an entry with no key is left out")
    func favouritesList() async throws {
        let body = WireBody.encoded(
            WireBody.favorites([
                WireBody.favorite(key: "fav-1", title: "Song", subtitle: "Daft Punk"),
                WireBody.favorite(kind: .artist, key: "fav-2", title: "Show"),
                WireBody.favorite(kind: .album, key: "", title: "No key"),
            ]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing("kind", "artist", with: "podcast", in: body))

        let list = try await servers(transport).favorites.list()

        #expect(list.entries.map(\.key) == ["fav-1", "fav-2"])
        #expect(list.entries.map(\.kind) == [.track, .other])
        #expect(list.total == 3)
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

    @Test("a listed favourite with an empty external id has no source, like an unknown provider")
    func emptyExternalIDHasNoSource() async throws {
        let transport = StubTransport(
            wire: WireBody.favorites([
                WireBody.favorite(
                    kind: .album, key: "k1", title: "A", provider: .deezer, externalID: ""),
                WireBody.favorite(
                    kind: .album, key: "k2", title: "B", provider: .deezer, externalID: "42"),
            ]))

        let list = try await servers(transport).favorites.list()

        #expect(
            list.entries.map(\.source) == [nil, HitSource(provider: "deezer", externalID: "42")])
    }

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

    @Test("a listed favourite with an empty subtitle has none")
    func emptySubtitleIsNone() async throws {
        let transport = StubTransport(
            wire: WireBody.favorites([
                WireBody.favorite(key: "fav-1", title: "Song", subtitle: ""),
                WireBody.favorite(key: "fav-2", title: "Other", subtitle: "Daft Punk"),
            ]))

        let list = try await servers(transport).favorites.list()

        #expect(list.entries.map(\.subtitle) == [nil, "Daft Punk"])
    }
}
