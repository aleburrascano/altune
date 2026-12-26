import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite("An artist page is the server's sections, in the server's order", .timeLimit(.minutes(1)))
struct ArtistPageServerTests {
    private func sections(_ page: ArtistPage) -> [ArtistSection] {
        guard case .served(let sections) = page else { return [] }
        return sections
    }

    private func isUnserved(_ page: ArtistPage) -> Bool {
        guard case .unserved = page else { return false }
        return true
    }

    private func read(_ body: String) async throws -> ArtistPage {
        try await Rig.liveServers(StubTransport(json: body)).catalog.detail.artistPage(
            of: ArtistWire.source)
    }

    @Test("an artist page is read from the artist route by its YouTube channel alone")
    func artistPageRoute() async throws {
        let transport = StubTransport(json: ArtistWire.daftPunk)

        _ = try await Rig.liveServers(transport).catalog.detail.artistPage(of: ArtistWire.source)

        let sent = try #require(transport.requests.first)
        #expect(transport.requests.count == 1)
        #expect(sent.method == "GET")
        #expect(sent.path == "/v1/search/artists/UC_daft")
        #expect(sent.query.isEmpty)
    }

    @Test("the sections keep the server's kinds and order, and each keeps its own items")
    func artistPageSections() async throws {
        let page = try await read(ArtistWire.daftPunk)

        let shown = sections(page)
        #expect(shown.map(\.kind) == [.topSongs, .albums, .eps, .appearsOn])
        #expect(
            shown.map { $0.items.map(\.title) } == [
                ["Get Lucky"], ["Discovery"], ["Alive 1997"], ["TRON: Legacy"],
            ])
        #expect(shown.map(\.isPartial) == [false, false, false, false])
        let song = try #require(shown.first?.items.first)
        #expect(song.kind == .track)
        #expect(song.subtitle == "Daft Punk")
        #expect(song.identityKey == "identity-lucky")
        #expect(song.favoriteKey == "fav-lucky")
        #expect(song.sources == [HitSource(provider: "youtube", externalID: "lucky")])
        #expect(shown.last?.items.first?.kind == .album)
    }

    @Test("each section kind the server sends is read as its own kind")
    func artistPageEveryKind() async throws {
        let wire = [
            "live", "singles", "compilations", "fans_also_like", "eps", "appears_on", "albums",
            "top_songs",
        ]
        let body = ArtistWire.page(wire.map { ArtistWire.section($0, []) })

        let page = try await read(body)

        #expect(
            sections(page).map(\.kind) == [
                .live, .singles, .compilations, .fansAlsoLike, .eps, .appearsOn, .albums,
                .topSongs,
            ])
    }

    @Test("a section the server names in partial is marked partial, and only that one")
    func artistPagePartial() async throws {
        let body = ArtistWire.page(
            [
                ArtistWire.section("top_songs", []),
                ArtistWire.section("albums", [ArtistWire.item("album", "d", title: "Discovery")]),
            ], partial: ["albums"])

        let page = try await read(body)

        #expect(sections(page).map(\.kind) == [.topSongs, .albums])
        #expect(sections(page).map(\.isPartial) == [false, true])
    }

    @Test("a partial value the app does not know marks no section partial")
    func artistPageOnlyUnknownPartial() async throws {
        let body = ArtistWire.page(
            [
                ArtistWire.section("top_songs", [ArtistWire.item("track", "l", title: "Lucky")]),
                ArtistWire.section("albums", [ArtistWire.item("album", "d", title: "Discovery")]),
            ], partial: ["mixtapes"])

        let page = try await read(body)

        #expect(sections(page).map(\.kind) == [.topSongs, .albums])
        #expect(sections(page).map(\.isPartial) == [false, false])
    }

    @Test("every item of a section stays in order, and every section of a partial group is marked")
    func artistPagePartialGroup() async throws {
        let body = ArtistWire.page(
            [
                ArtistWire.section(
                    "albums",
                    [
                        ArtistWire.item("album", "d", title: "Discovery"),
                        ArtistWire.item("album", "h", title: "Homework"),
                    ]),
                ArtistWire.section("live", [ArtistWire.item("album", "a", title: "Alive 2007")]),
                ArtistWire.section(
                    "compilations",
                    [
                        ArtistWire.item("album", "m", title: "Musique Vol. 1"),
                        ArtistWire.item("album", "t", title: "TRON: Legacy"),
                        ArtistWire.item("album", "x", title: "Daft Club"),
                    ]),
                ArtistWire.section("singles", [ArtistWire.item("album", "o", title: "One")]),
            ], partial: ["albums", "live", "compilations"])

        let page = try await read(body)

        let shown = sections(page)
        let titles = shown.map { $0.items.map(\.title) }
        #expect(shown.map(\.kind) == [.albums, .live, .compilations, .singles])
        #expect(titles.first == ["Discovery", "Homework"])
        #expect(titles.dropFirst(1).first == ["Alive 2007"])
        #expect(titles.dropFirst(2).first == ["Musique Vol. 1", "TRON: Legacy", "Daft Club"])
        #expect(titles.last == ["One"])
        #expect(shown.map(\.isPartial) == [true, true, true, false])
    }

    @Test("an artist channel the server refuses to read is an unserved page, with nothing to retry")
    func artistPageRejected() async throws {
        let transport = StubTransport(refusing: 400)

        let page = try? await Rig.liveServers(transport).catalog.detail.artistPage(
            of: ArtistWire.source)

        #expect(page.map(isUnserved) == true)
        #expect(transport.requests.count == 1)
    }

    @Test(
        "an artist page with a section kind, partial value, item kind or source it does not know still opens"
    )
    func artistPageUnknownValues() async throws {
        let body = ArtistWire.page(
            [
                ArtistWire.section("mixtapes", [ArtistWire.item("album", "m", title: "Mixtape")]),
                ArtistWire.section("albums", [ArtistWire.item("podcast", "d", title: "Discovery")]),
                ArtistWire.section(
                    "fans_also_like",
                    [
                        ArtistWire.item("artist", "j", title: "Justice")
                            .replacingOccurrences(
                                of: "\"provider\":\"youtube\"", with: "\"provider\":\"tidal\"")
                    ]),
            ], partial: ["mixtapes", "albums"])

        let page = try await read(body)

        let shown = sections(page)
        #expect(shown.map(\.kind) == [.albums, .fansAlsoLike])
        #expect(shown.map(\.isPartial) == [true, false])
        #expect(shown.first?.items.first?.kind == .other)
        #expect(shown.first?.items.first?.title == "Discovery")
        #expect(shown.last?.items.first?.title == "Justice")
        #expect(shown.last?.items.first?.sources == [])
    }

    @Test("an artist page with no sections is an empty page, not a failure")
    func artistPageEmpty() async throws {
        let transport = StubTransport(json: ArtistWire.page([]))

        let page = try await Rig.liveServers(transport).catalog.detail.artistPage(
            of: ArtistWire.source)

        #expect(transport.requests.count == 1)
        #expect(!isUnserved(page))
        #expect(sections(page).isEmpty)
    }

    @Test("an artist the server does not serve is an unserved page, not an empty one")
    func artistPageNotServed() async throws {
        let transport = StubTransport(refusing: 404)

        let page = try await Rig.liveServers(transport).catalog.detail.artistPage(
            of: ArtistWire.source)

        #expect(isUnserved(page))
        #expect(transport.requests.count == 1)
    }

    @Test("an artist page the server fails to give is the server's failure")
    func artistPageFails() async {
        let transport = StubTransport(refusing: 503)

        let failure = await #expect(throws: RequestFailure.self) {
            try await Rig.liveServers(transport).catalog.detail.artistPage(of: ArtistWire.source)
        }

        #expect(failure == .refused(.server))
    }

    @Test("an artist from a source the artist route cannot read is unserved and asks nothing")
    func artistPageOtherSource() async throws {
        let transport = StubTransport(json: ArtistWire.daftPunk)

        let page = try await Rig.liveServers(transport).catalog.detail.artistPage(
            of: HitSource(provider: "deezer", externalID: "27"))

        #expect(isUnserved(page))
        #expect(transport.requests.isEmpty)
    }
}
