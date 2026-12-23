import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "The server's results become the app's own values once, in the adapter", .timeLimit(.minutes(1))
)
struct WireMappingTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    private func firstPage(_ transport: StubTransport) async throws -> SearchPage {
        try await servers(transport).catalog.search.search(SearchRequest(query: "daft", limit: 20))
    }

    @Test("a result carries what the server said about ownership, and nothing else")
    func ownership() async throws {
        let owned = WireBody.hit(
            id: "1",
            extras: Schema.ExtrasDTO(
                album: "Discovery", duration: 245, explicit: false,
                featuredArtists: [.init(name: "Romanthony", role: .featured)],
                ownedAcquisitionStatus: .ready, ownedTrackId: "u1",
                previewUrl: "https://preview.altune.test/1.mp3", trackNumber: 3, year: 2001))
        let plain = WireBody.hit(id: "2")
        let album = WireBody.hit(
            kind: .album, id: "3", extras: Schema.ExtrasDTO(ownedCount: 4, trackCount: 14))
        let transport = StubTransport(wire: WireBody.page([owned, plain, album]))

        let page = try await firstPage(transport)

        #expect(
            page.results == [
                Hit(kind: .track, title: "One More Time") {
                    $0.subtitle = "Daft Punk"
                    $0.imageURL = URL(string: "https://img.altune.test/1.jpg")
                    $0.identityKey = "identity-1"
                    $0.favoriteKey = "fav-1"
                    $0.sources = [HitSource(provider: "deezer", externalID: "1")]
                    $0.year = 2001
                    $0.durationSeconds = 245
                    $0.explicit = false
                    $0.album = "Discovery"
                    $0.trackNumber = 3
                    $0.previewURL = URL(string: "https://preview.altune.test/1.mp3")
                    $0.featuredArtists = ["Romanthony"]
                    $0.ownership = Ownership(trackID: "u1", status: .ready)
                    $0.resultSignature = "sig"
                    $0.confidence = .high
                },
                MappedHit.plain(id: "2"),
                Hit(kind: .album, title: "One More Time") {
                    $0.subtitle = "Daft Punk"
                    $0.imageURL = URL(string: "https://img.altune.test/3.jpg")
                    $0.identityKey = "identity-3"
                    $0.favoriteKey = "fav-3"
                    $0.sources = [HitSource(provider: "deezer", externalID: "3")]
                    $0.trackCount = 14
                    $0.ownedCount = 4
                    $0.resultSignature = "sig"
                    $0.confidence = .high
                },
            ])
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

    @Test("a result kind the app does not know reads as other")
    func unknownKind() async throws {
        let body = WireBody.encoded(
            WireBody.page([
                WireBody.hit(kind: .artist, id: "1"),
                WireBody.hit(kind: .playlist, id: "2"),
                WireBody.hit(kind: .unknown, id: "3"),
            ]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing("kind", "artist", with: "podcast", in: body))

        let page = try await firstPage(transport)

        #expect(page.results.map(\.kind) == [.other, .playlist, .other])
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

    @Test("a source from a provider the app does not know is dropped")
    func unknownProvider() async throws {
        let body = WireBody.encoded(WireBody.page([WireBody.hit(provider: .deezer, id: "1")]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing("provider", "deezer", with: "napster2", in: body))

        let page = try await firstPage(transport)

        #expect(page.results.first?.sources == [])
    }

    @Test("a source with no external id is dropped")
    func sourceWithoutID() async throws {
        var wire = WireBody.hit(kind: .album, id: "")
        wire.sources.append(.init(externalId: "i9", provider: .itunes, url: "https://x.test/i9"))
        let transport = StubTransport(wire: WireBody.page([wire]))

        let page = try await firstPage(transport)

        let hit = try #require(page.results.first)
        #expect(hit.sources == [HitSource(provider: "itunes", externalID: "i9")])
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

    @Test("an owned hit with a status the app does not know reads as in the library")
    func unknownAcquisitionStatus() async throws {
        let extras = Schema.ExtrasDTO(ownedAcquisitionStatus: .ready, ownedTrackId: "u1")
        let body = WireBody.encoded(WireBody.page([WireBody.hit(extras: extras)]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing(
                "owned_acquisition_status", "ready", with: "archived", in: body))

        let page = try await firstPage(transport)

        let hit = try #require(page.results.first)
        #expect(
            hit
                == Hit(kind: .track, title: "One More Time") {
                    $0.subtitle = "Daft Punk"
                    $0.imageURL = URL(string: "https://img.altune.test/9.jpg")
                    $0.identityKey = "identity-9"
                    $0.favoriteKey = "fav-9"
                    $0.sources = [HitSource(provider: "deezer", externalID: "9")]
                    $0.ownership = Ownership(trackID: "u1", status: .unknown)
                    $0.resultSignature = "sig"
                    $0.confidence = .high
                })
    }

    @Test("a value the app does not know in a field it never shows does not fail the reply")
    func unknownValuesElsewhere() async throws {
        let extras = Schema.ExtrasDTO(
            artworkPath: .provider, featuredArtists: [.init(name: "X", role: .featured)],
            recordType: .single, resolutionTier: .isrc, source: .library)
        var body = WireBody.encoded(WireBody.page([WireBody.hit(extras: extras)]))
        for (field, known, unknown) in [
            ("artwork_path", "provider", "holographic"), ("record_type", "single", "mixtape"),
            ("resolution_tier", "isrc", "vibes"), ("source", "library", "cloud"),
            ("role", "featured", "remixer"), ("confidence", "high", "certain"),
        ] {
            body = UnknownWireValue.replacing(field, known, with: unknown, in: body)
        }
        let transport = StubTransport(json: body)

        let page = try await firstPage(transport)

        #expect(
            page.results == [
                Hit(kind: .track, title: "One More Time") {
                    $0.subtitle = "Daft Punk"
                    $0.imageURL = URL(string: "https://img.altune.test/9.jpg")
                    $0.identityKey = "identity-9"
                    $0.favoriteKey = "fav-9"
                    $0.sources = [HitSource(provider: "deezer", externalID: "9")]
                    $0.featuredArtists = ["X"]
                    $0.resultSignature = "sig"
                    $0.confidence = .low
                }
            ])
    }

    @Test("an empty search id from the server is no search id")
    func emptySearchID() async throws {
        let page = try await firstPage(StubTransport(wire: WireBody.page([], searchID: "")))

        #expect(page.searchID == nil)
    }
}
