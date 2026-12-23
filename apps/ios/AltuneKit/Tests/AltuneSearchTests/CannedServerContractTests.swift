import AltuneAuthTesting
import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneStrings
import Foundation
import Testing

enum CannedKind: String, CaseIterable, Sendable, CustomTestStringConvertible {
    case canned
    case openAPI

    var testDescription: String { rawValue }
}

private let cannedHits: [(kind: Schema.ResultKindName, title: String)] = [
    (.album, "Discovery"),
    (.album, "Random Access Memories"),
    (.track, "Get Lucky"),
    (.track, "One More Time"),
    (.track, "Digital Love"),
    (.track, "Harder, Better, Faster, Stronger"),
    (.artist, "Daft Punk"),
]

private let cannedUnreleased = ["Lost Tape", "Studio Sketch"]

private func libraryIDs(_ scene: ScreenFixtures.LibraryScene) -> [String] {
    switch scene {
    case .short:
        return ["u1", "u2"]
    case .paged, .nextPageFails:
        return (1...150).map { "p\($0)" }
    }
}

private func servers(_ kind: CannedKind, library: ScreenFixtures.LibraryScene) -> SearchServers {
    switch kind {
    case .canned:
        return ScreenFixtures.servers(library: library).all
    case .openAPI:
        let server = WireServer()
        server.stockSearch(cannedHits)
        server.stockUnreleased(cannedUnreleased)
        server.stockLibrary(libraryIDs(library))
        let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")
        return LiveSearch.servers(
            serverURL: baseURL, transport: StubTransport { server.reply($0) },
            tokens: FixedTokens(token: "tok-1"))
    }
}

@MainActor
@Suite("The canned screen servers answer as the OpenAPI adapters do", .timeLimit(.minutes(1)))
struct CannedServerContractTests {
    @Test(
        "a search answers only the results of its kinds, in the order the server ranked them",
        arguments: CannedKind.allCases,
        [
            KindsCase(
                kinds: [],
                titles: [
                    "Discovery", "Random Access Memories", "Get Lucky", "One More Time",
                    "Digital Love", "Harder, Better, Faster, Stronger", "Daft Punk",
                ]),
            KindsCase(
                kinds: [.track],
                titles: [
                    "Get Lucky", "One More Time", "Digital Love",
                    "Harder, Better, Faster, Stronger",
                ]),
            KindsCase(
                kinds: [.album, .artist],
                titles: ["Discovery", "Random Access Memories", "Daft Punk"]),
        ])
    func searchKinds(kind: CannedKind, kinds: KindsCase) async throws {
        let search = servers(kind, library: .short).catalog.search

        let page = try await search.search(
            SearchRequest(query: "daft punk", limit: 20) { $0.kinds = kinds.kinds })

        #expect(page.results.map(\.title) == kinds.titles)
    }

    @Test(
        "a search answers at most its limit from its offset, and says whether more are left",
        arguments: CannedKind.allCases
    )
    func searchPages(kind: CannedKind) async throws {
        let search = servers(kind, library: .short).catalog.search

        let middle = try await search.search(
            SearchRequest(query: "daft punk", limit: 2) { $0.offset = 1 })
        let last = try await search.search(
            SearchRequest(query: "daft punk", limit: 2) { $0.offset = 6 })

        #expect(middle.results.map(\.title) == ["Random Access Memories", "Get Lucky"])
        #expect(middle.hasMore)
        #expect(last.results.map(\.title) == ["Daft Punk"])
        #expect(!last.hasMore)
    }

    @Test(
        "an artist's unreleased list keeps only the songs whose title holds the text, in any case",
        arguments: CannedKind.allCases,
        [
            (query: "", titles: ["Lost Tape", "Studio Sketch"]),
            (query: "studio", titles: ["Studio Sketch"]),
            (query: "LOST", titles: ["Lost Tape"]),
            (query: "demo", titles: []),
        ] as [(query: String, titles: [String])])
    func unreleasedByText(kind: CannedKind, match: (query: String, titles: [String])) async throws {
        let clock = ManualWallClock(start: Rig.start)
        let world = servers(kind, library: .short)
        let found = try await world.catalog.search.search(
            SearchRequest(query: "daft punk", limit: 20) { $0.kinds = [.artist] })
        let hit = try #require(found.results.first)
        let artist = try #require(DetailTarget(hit: hit))
        let model = SearchFeature(
            servers: world, device: SearchDevice(playback: RecordingPlayback(), clock: clock),
            reporting: SearchReporting(signals: .silent, makeEventID: { Rig.eventID })
        ).makeUnreleasedList(artist)
        await model.load()
        let sleeping = clock.pendingDeadlines.count

        if !match.query.isEmpty {
            model.edit(match.query)
            try await clock.waitForSleepers(sleeping + 1)
            clock.advance(by: 0.25)
            await model.settled()
        }

        #expect(model.view.rows.map(\.title) == match.titles)
    }

    @Test(
        "a library is read a page at a time, by offset and limit, with the whole total",
        arguments: CannedKind.allCases,
        [
            LibraryCase(scene: .short, offset: 1, limit: 1, ids: ["u2"], total: 2),
            LibraryCase(scene: .paged, offset: 0, limit: 2, ids: ["p1", "p2"], total: 150),
            LibraryCase(
                scene: .paged, offset: 100, limit: 100, ids: (101...150).map { "p\($0)" },
                total: 150),
            LibraryCase(scene: .nextPageFails, offset: 0, limit: 1, ids: ["p1"], total: 150),
        ])
    func libraryPages(kind: CannedKind, page: LibraryCase) async throws {
        let detail = servers(kind, library: page.scene).catalog.detail

        let read = try await detail.libraryTracks(
            .album(identityKey: "id-discovery"),
            LibraryPageRequest(offset: page.offset, limit: page.limit))

        #expect(read.items.map(\.id) == page.ids.map { TrackID($0) })
        #expect(read.total == page.total)
    }
}

struct KindsCase: Sendable, CustomTestStringConvertible {
    let kinds: [HitKind]
    let titles: [String]

    var testDescription: String { "kinds \(kinds)" }
}

struct LibraryCase: Sendable, CustomTestStringConvertible {
    let scene: ScreenFixtures.LibraryScene
    let offset: Int
    let limit: Int
    let ids: [String]
    let total: Int

    var testDescription: String { "\(scene.rawValue) from \(offset), \(limit)" }
}

@MainActor
@Suite("The canned screens show the page each capture is for", .timeLimit(.minutes(1)))
struct CannedSceneTests {
    private let clock = ManualWallClock(start: Rig.start)

    private func feature(_ scene: ScreenFixtures.LibraryScene) -> SearchFeature {
        SearchFeature(
            servers: ScreenFixtures.servers(library: scene),
            device: SearchDevice(playback: RecordingPlayback(), clock: clock),
            reporting: SearchReporting(signals: .silent, makeEventID: { Rig.eventID }))
    }

    private func albumLibrary(_ scene: ScreenFixtures.LibraryScene) async throws -> LibraryTracks {
        let page = try await ScreenFixtures.servers(library: scene).search.search(
            SearchRequest(query: "daft punk", limit: 20))
        let album = try #require(page.results.first { $0.title == ScreenFixtures.albumTitle })
        let model = feature(scene).makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await model.load()
        return try #require(model.library.tracks)
    }

    @Test("the first page of the canned search has the artist on top and three sections")
    func firstPage() async throws {
        let page = try await ScreenFixtures.servers().search.search(
            SearchRequest(query: "daft punk", limit: 20))

        #expect(page.topResult?.title == "Daft Punk")
        #expect(page.sections.map(\.kind) == [.album, .track, .artist])
    }

    @Test("a first page of chosen kinds has its first result on top and the rest in sections")
    func firstPageOfKinds() async throws {
        let page = try await ScreenFixtures.servers().search.search(
            SearchRequest(query: "daft punk", limit: 20) { $0.kinds = [.album, .artist] })

        #expect(page.topResult?.title == "Discovery")
        #expect(page.sections.map(\.kind) == [.album, .artist])
        #expect(
            page.sections.map { $0.previewItems.map(\.title) }
                == [["Random Access Memories"], ["Daft Punk"]])
    }

    @Test("a later page of the canned search has no top result and no sections")
    func laterPage() async throws {
        let page = try await ScreenFixtures.servers().search.search(
            SearchRequest(query: "daft punk", limit: 2) { $0.offset = 2 })

        #expect(page.topResult == nil)
        #expect(page.sections.isEmpty)
    }

    @Test("every canned album, track and artist opens its own page")
    func everyHitOpens() async throws {
        let search = feature(.short).makeSearchModel()
        await search.submit(ScreenFixtures.query)
        let hits = try #require(search.results?.firstPage?.results)

        #expect(
            hits.map(\.title) == [
                "Discovery", "Random Access Memories", "Get Lucky", "One More Time",
                "Digital Love", "Harder, Better, Faster, Stronger", "Daft Punk",
            ])
        for hit in hits {
            let phase = try await openedPhase(of: hit)
            #expect(phase == .ready(hit), "\(hit.title) did not open")
        }
    }

    @Test("the canned results offer see all on the track section and preview both unreleased songs")
    func resultsPreviews() async throws {
        let search = feature(.short).makeSearchModel()
        await search.submit(ScreenFixtures.query)
        let results = try #require(search.results)

        #expect(results.firstPage?.sections.map(\.seeAllFilter) == [nil, .track, nil])
        guard case .preview(let songs, _) = results.unreleasedPreview else {
            Issue.record("the unreleased preview is \(results.unreleasedPreview)")
            return
        }
        #expect(songs.map(\.title) == ["Lost Tape", "Studio Sketch"])
    }

    @Test("the canned unreleased song Lost Tape lists its 3 versions")
    func versions() async throws {
        let query = try #require(SearchQuery.query(ScreenFixtures.query))
        let songs = try await ScreenFixtures.servers().search.unreleased(matching: query)
        let row = UnreleasedRowValue(try #require(songs.first { $0.title == "Lost Tape" }))

        #expect(row.versionsText == Strings.Search.Versions.count(count: 3))
        #expect(row.versions.map(\.text) == ["Original", "Snippet", "Lost Tape (demo)"])
    }

    private func openedPhase(of hit: Hit) async throws -> ResolutionPhase {
        let target = try #require(DetailTarget(hit: hit))
        let feature = feature(.short)
        switch target.kind {
        case .album:
            let page = feature.makeAlbumDetail(target)
            await page.load()
            return page.resolution.phase
        case .track:
            let page = feature.makeTrackDetail(target)
            await page.load()
            return page.resolution.phase
        case .artist:
            let page = feature.makeArtistDetail(target)
            await page.load()
            return page.resolution.phase
        }
    }

    @Test("the paged album library shows the rest of its 150 songs once its 100th row appears")
    func pagedLibrary() async throws {
        let library = try await albumLibrary(.paged)

        await library.rowAppeared("p100")

        #expect(library.view.shownIDs == (1...150).map { TrackID("p\($0)") })
        #expect(library.view.shownEnd == .nothing)
    }

    @Test("the album library whose next page fails ends in a retry row once its 100th row appears")
    func libraryWithAFailingNextPage() async throws {
        let library = try await albumLibrary(.nextPageFails)

        await library.rowAppeared("p100")

        #expect(library.view.shownIDs == (1...100).map { TrackID("p\($0)") })
        #expect(
            library.view.shownEnd
                == .retry("Couldn't load more. You seem to be offline. Try again."))
    }
}
