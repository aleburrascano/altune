import AltuneSearch
import AltuneTestSupport
import Testing

@MainActor
@Suite(
    "An album's or artist's library section reads its tracks a page at a time",
    .timeLimit(.minutes(1)))
struct LibraryPagingTests {
    let rig = Rig()

    @Test("an album's library shows 100 tracks, then the next 100 on asking, until the total")
    func albumLibraryNextPage() async throws {
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        let tracks = (1...150).map {
            LibraryTrack(
                id: "u\($0)", title: "Song \($0)", artist: "Daft Punk", album: nil,
                durationSeconds: nil, status: .ready)
        }
        await rig.detail.set(library: .success(LibraryTrackPage(items: tracks, total: 150)))
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await model.load()
        let library = try #require(model.library)
        let first = library.value?.items.count
        let hadMore = library.hasMore

        await library.loadMore()

        #expect(first == 100)
        #expect(hadMore)
        #expect(library.value?.items == tracks)
        #expect(!library.hasMore)
    }

    @Test(
        "a look again rereads as many rows as are shown, at least 100 and at most 2000",
        arguments: [
            (shown: nil, limit: 100), (shown: 40, limit: 100), (shown: 150, limit: 150),
            (shown: 2000, limit: 2000),
        ] as [(shown: Int?, limit: Int)]
    )
    func rereadSize(shown: Int?, limit: Int) {
        let page = shown.map { LibraryTrackPage(items: Self.tracks($0), total: 5000) }

        #expect(LibraryPageRequest.rereading(page) == LibraryPageRequest(offset: 0, limit: limit))
    }

    @Test("a library section shows at most 2000 rows, whatever the total")
    func shownRowsAreBounded() {
        let below = LibraryTrackPage(items: Self.tracks(1999), total: 5000)
        let atBound = LibraryTrackPage(items: Self.tracks(2000), total: 5000)

        #expect(below.nextPage == LibraryPageRequest(offset: 1999, limit: 1))
        #expect(atBound.nextPage == nil)
    }

    @Test(
        "next pages from any shown count reach the total or 2000 rows, never more, without a gap",
        arguments: Seeded.numbers(seed: 2000, count: 60, in: 0...6000)
    )
    func pagingProperties(seed: Int) {
        var random = Seeded(seed: UInt64(seed))
        let total = Int.random(in: 0...5000, using: &random)
        let shown = Int.random(in: 0...min(total, 2000), using: &random)
        var page = LibraryTrackPage(items: Self.tracks(shown), total: total)

        let reread = LibraryPageRequest.rereading(page)
        #expect(reread.offset == 0)
        #expect(reread.limit == min(2000, max(100, shown)))
        while let next = page.nextPage {
            #expect(next.offset == page.items.count)
            #expect(next.limit > 0)
            #expect(next.offset + next.limit <= 2000)
            let count = min(next.limit, total - next.offset)
            page = page.adding(
                LibraryTrackPage(
                    items: Array(Self.tracks(next.offset + count)[next.offset...]), total: total))
        }

        #expect(page.items.count == min(total, 2000))
        #expect(!page.hasMore)
    }

    @Test("a next library page that fails says why under the rows, and is not also reported")
    func failedNextPageIsShownOnly() async throws {
        let seen = Seen()
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(
            library: .success(LibraryTrackPage(items: Self.tracks(150), total: 150)))
        let feature = SearchFeature(
            servers: SearchServers(
                search: rig.search, detail: rig.detail, favorites: rig.favorites,
                library: rig.library),
            playback: rig.playback, clock: rig.clock, signals: seen.signals,
            makeEventID: { Rig.eventID })
        let model = feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await model.load()
        let library = try #require(model.library)
        await rig.detail.set(library: .failure(.offline))

        await library.loadMore()

        #expect(library.more.failure != nil)
        #expect(library.value?.items.count == 100)
        #expect(seen.reports.isEmpty)
    }

    @Test("load more asked behind a look again that leaves no next page ends idle, not loading")
    func loadMoreAfterLastPage() async throws {
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(
            library: .success(LibraryTrackPage(items: Self.tracks(150), total: 150)))
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await model.load()
        let library = try #require(model.library)
        let gate = Gate()
        await rig.detail.holdLibrary(behind: gate)
        await rig.detail.set(
            library: .success(LibraryTrackPage(items: Self.tracks(100), total: 100)))
        let asked = await rig.detail.log.calls.count

        let looking = Task { await library.refresh() }
        try await rig.detail.log.waitForCalls(asked + 1)
        let loading = Task { await library.loadMore() }
        try await eventually { library.waitingReads == 1 }
        await gate.open()
        await ended(looking)
        await ended(loading)

        #expect(library.more == .idle)
        #expect(!library.showsLoadMore)
        #expect(library.value?.items.count == 100)
    }

    private static func tracks(_ count: Int) -> [LibraryTrack] {
        (0..<count).map {
            LibraryTrack(
                id: "u\($0)", title: "Song", artist: "Daft Punk", album: nil, durationSeconds: nil,
                status: .ready)
        }
    }
}
