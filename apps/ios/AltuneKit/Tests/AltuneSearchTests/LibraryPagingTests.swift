import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Observation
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
            (shown: 2000, limit: 2000), (shown: 2100, limit: 2000),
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
        var pagesRead = 0
        while let next = page.nextPage, pagesRead < Self.mostPagesToTheCap {
            pagesRead += 1
            let shownCount = page.items.count
            #expect(next.offset == shownCount)
            #expect(next.limit > 0)
            #expect(next.offset + next.limit <= 2000)
            let count = max(0, min(next.limit, total - next.offset))
            page = page.adding(
                LibraryTrackPage(
                    items: Array(Self.tracks(next.offset + count)[next.offset...]), total: total))
        }

        let shownCount = page.items.count
        let hasMore = page.hasMore
        #expect(shownCount == min(total, 2000))
        #expect(!hasMore)
    }

    @Test(
        "a next page's total replaces the shown one, so a library that grew or shrank pages by it",
        arguments: [
            NextTotal(first: 200, next: 350, nextPage: LibraryPageRequest(offset: 200, limit: 100)),
            NextTotal(first: 250, next: 200, nextPage: nil),
        ]
    )
    func nextPageTotalWins(_ totals: NextTotal) {
        let first = LibraryTrackPage(items: Self.tracks(100), total: totals.first)
        let second = LibraryTrackPage(
            items: Array(Self.tracks(200)[100...]), total: totals.next)

        let page = first.adding(second)
        let shownCount = page.items.count
        let total = page.total
        let hasMore = page.hasMore
        let nextPage = page.nextPage

        #expect(shownCount == 200)
        #expect(total == totals.next)
        #expect(hasMore == (totals.nextPage != nil))
        #expect(nextPage == totals.nextPage)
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
        let shownCount = library.value?.items.count

        #expect(library.more.failure != nil)
        #expect(shownCount == 100)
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
        #expect(library.value?.items == Self.tracks(100))
        #expect(await rig.detail.log.calls.count == asked + 1)
    }

    private static let mostPagesToTheCap =
        LibraryTrackPage.maximumShown / LibraryTrackPage.pageSize + 1

    fileprivate static func tracks(_ count: Int) -> [LibraryTrack] {
        (0..<count).map {
            LibraryTrack(
                id: "u\($0)", title: "Song", artist: "Daft Punk", album: nil, durationSeconds: nil,
                status: .ready)
        }
    }
}

extension LibraryPagingTests {
    @Test("a load more asked while one runs sends no second read")
    func loadMoreWhileOneRuns() async throws {
        let library = try await shownLibrary(Self.page(250))
        let gate = Gate()
        await rig.detail.holdLibrary(behind: gate)
        let asked = await libraryReads()

        let first = Task { await library.loadMore() }
        try await rig.detail.log.waitForCalls(1 + asked, matching: isLibrary)
        let tapping = try await tapWhileHeld(library)
        await gate.open()
        await ended(first)
        await ended(tapping)

        #expect(await libraryReads() == asked + 1)
        #expect(library.value?.items == Self.tracks(200))
    }

    @Test(
        "a load more asked on rows with no next page sends nothing, even if the look again finds one"
    )
    func loadMoreWithoutNextPage() async throws {
        let library = try await shownLibrary(Self.page(100))
        let gate = Gate()
        await rig.detail.holdLibrary(behind: gate)
        await rig.detail.set(library: .success(Self.page(250)))
        let asked = await libraryReads()

        let looking = Task { await library.refresh() }
        try await rig.detail.log.waitForCalls(1 + asked, matching: isLibrary)
        let tapping = try await tapWhileHeld(library)
        await gate.open()
        await ended(looking)
        await ended(tapping)

        #expect(await libraryReads() == asked + 1)
        #expect(library.value?.items == Self.tracks(100))
    }

    @Test("a load more asked while nothing is shown sends nothing, even once the first page shows")
    func loadMoreWithNothingShown() async throws {
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(library: .success(Self.page(250)))
        let gate = Gate()
        await rig.detail.holdLibrary(behind: gate)
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))

        let loading = Task { await model.load() }
        try await rig.detail.log.waitForCalls(1, matching: isLibrary)
        let library = try #require(model.library)
        let tapping = try await tapWhileHeld(library)
        await gate.open()
        await ended(loading)
        await ended(tapping)

        #expect(await libraryReads() == 1)
        #expect(library.value?.items == Self.tracks(100))
    }

    @Test("a look again after load more rereads every shown row, so none drop off")
    func lookAgainKeepsTheShownRows() async throws {
        let library = try await shownLibrary(Self.page(250))
        await ended { await library.loadMore() }

        await ended { await library.refresh() }

        #expect(library.value?.items == Self.tracks(200))
        #expect(library.hasMore)
    }

    @Test(
        "a look again clears a failed next page when no next page is left, and keeps it while one is",
        arguments: [(total: 100, nextPageLeft: false), (total: 250, nextPageLeft: true)])
    func lookAgainSettlesAFailedNextPage(total: Int, nextPageLeft: Bool) async throws {
        let library = try await shownLibrary(Self.page(250))
        await rig.detail.set(library: .failure(.offline))
        await ended { await library.loadMore() }
        await rig.detail.set(library: .success(Self.page(total)))

        await ended { await library.refresh() }

        #expect(library.hasMore == nextPageLeft)
        #expect((library.more.failure != nil) == nextPageLeft)
        #expect(library.showsLoadMore == nextPageLeft)
        #expect(library.more.canLoad(after: library.value) == nextPageLeft)
    }

    @Test("a library load more cancelled while it waits for its turn leaves load more as it was")
    func cancelledLoadMoreLeavesItIdle() async throws {
        let library = try await shownLibrary(Self.page(250))
        let gate = Gate()
        await rig.detail.holdLibrary(behind: gate)
        let asked = await libraryReads()

        let looking = Task { await library.refresh() }
        try await rig.detail.log.waitForCalls(1 + asked, matching: isLibrary)
        let paging = Task { await library.loadMore() }
        try await eventually { library.waitingReads == 1 }
        paging.cancel()
        await ended(paging)
        let more = library.more
        await gate.open()
        await ended(looking)

        #expect(more == .idle)
        #expect(library.showsLoadMore)
        #expect(library.more.canLoad(after: library.value))
    }

    @Test(
        "a load more waiting behind a look again that leaves no next page shows loading until it ends"
    )
    func waitingLoadMoreShowsLoading() async throws {
        let library = try await shownLibrary(Self.page(250))
        let first = Gate()
        await rig.detail.holdLibrary(behind: first)
        await rig.detail.set(library: .success(Self.page(100)))
        let asked = await libraryReads()
        let looking = Task { await library.refresh() }
        try await rig.detail.log.waitForCalls(1 + asked, matching: isLibrary)
        let second = Gate()
        await rig.detail.holdLibrary(behind: second)
        let lookingAgain = Task { await library.refresh() }
        try await eventually { library.waitingReads == 1 }
        let paging = Task { await library.loadMore() }
        try await eventually { library.waitingReads == 2 }

        await first.open()
        await ended(looking)
        try await rig.detail.log.waitForCalls(2 + asked, matching: isLibrary)
        let hadMore = library.hasMore
        let more = library.more
        let showed = library.showsLoadMore
        await second.open()
        await ended(lookingAgain)
        await ended(paging)

        #expect(!hadMore)
        #expect(more == .loading)
        #expect(showed)
        #expect(library.more == .idle)
        #expect(!library.showsLoadMore)
    }

    private func shownLibrary(_ page: LibraryTrackPage) async throws -> Loader<LibraryTrackPage> {
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(library: .success(page))
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await ended { await model.load() }
        return try #require(model.library)
    }

    private func tapWhileHeld(_ held: Loader<LibraryTrackPage>) async throws -> Task<Void, Never> {
        let tap = Tap()
        let tapping = Task {
            await held.loadMore()
            tap.ended = true
        }
        try await eventually { tap.ended || held.waitingReads == 1 }
        return tapping
    }

    private func libraryReads() async -> Int {
        await rig.detail.log.count(matching: isLibrary)
    }

    private static func page(_ count: Int) -> LibraryTrackPage {
        LibraryTrackPage(items: tracks(count), total: count)
    }
}

@MainActor
@Observable
private final class Tap {
    var ended = false
}

@Sendable private func isLibrary(_ call: FakeDetailServer.Call) -> Bool {
    guard case .library = call else { return false }
    return true
}

struct NextTotal: Sendable, CustomTestStringConvertible {
    let first: Int
    let next: Int
    let nextPage: LibraryPageRequest?

    var testDescription: String {
        "total \(first) then \(next)"
    }
}
