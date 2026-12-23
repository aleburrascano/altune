import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Testing

@MainActor
@Suite(
    "An album's or artist's library section reads its tracks a page at a time",
    .timeLimit(.minutes(1)))
struct LibraryPagingTests {
    let rig = Rig()

    @Test("the last row appearing shows the next page's rows after the shown ones, up to the total")
    func lastRowShowsTheNextPage() async throws {
        let (_, library) = try await shownLibrary(Self.page(150))
        let asked = await libraryReads()

        await ended { await library.rowAppeared("u99") }

        #expect(library.view.shownIDs == Self.ids(150))
        #expect(library.view.shownEnd == .nothing)
        #expect(await libraryReads() == asked + 1)
    }

    @Test("a row that appears and is not the last asks for nothing")
    func rowBeforeTheLastAsksNothing() async throws {
        let (_, library) = try await shownLibrary(Self.page(250))
        let asked = await libraryReads()

        await ended { await library.rowAppeared("u98") }
        await ended { await library.rowAppeared("u0") }

        #expect(await libraryReads() == asked)
        #expect(library.view.shownIDs == Self.ids(100))
        #expect(library.view.shownEnd == .nothing)
    }

    @Test("a next page that fails ends the list in a retry row that says why, and Retry shows it")
    func failedPageEndsInARetryRow() async throws {
        let (_, library) = try await shownLibrary(Self.page(150))
        await rig.detail.set(library: .failure(.offline))

        await ended { await library.rowAppeared("u99") }
        let failedEnd = library.view.shownEnd
        let failedIDs = library.view.shownIDs
        await rig.detail.set(library: .success(Self.page(150)))
        await ended { await library.retryNextPage() }

        #expect(failedEnd == .retry("Couldn't load more. You seem to be offline. Try again."))
        #expect(failedIDs == Self.ids(100))
        #expect(library.view.shownIDs == Self.ids(150))
        #expect(library.view.shownEnd == .nothing)
    }

    @Test("after a failed page the last row appearing again asks nothing, so only Retry asks")
    func lastRowAfterAFailureAsksNothing() async throws {
        let (_, library) = try await shownLibrary(Self.page(150))
        await rig.detail.set(library: .failure(.offline))
        await ended { await library.rowAppeared("u99") }
        await rig.detail.set(library: .success(Self.page(150)))
        let asked = await libraryReads()

        await ended { await library.rowAppeared("u99") }

        #expect(await libraryReads() == asked)
        #expect(
            library.view.shownEnd
                == .retry("Couldn't load more. You seem to be offline. Try again."))
    }

    @Test(
        "a look again rereads as many rows as are shown, at least 100 and at most 2000",
        arguments: [
            (shown: nil, limit: 100), (shown: 40, limit: 100), (shown: 99, limit: 100),
            (shown: 100, limit: 100), (shown: 101, limit: 101), (shown: 150, limit: 150),
            (shown: 2000, limit: 2000), (shown: 2001, limit: 2000), (shown: 2100, limit: 2000),
        ] as [(shown: Int?, limit: Int)]
    )
    func rereadSize(shown: Int?, limit: Int) {
        let page = shown.map { LibraryTrackPage(items: Self.tracks($0), total: 5000) }

        #expect(LibraryPageRequest.rereading(page) == LibraryPageRequest(offset: 0, limit: limit))
    }

    @Test(
        "the next page asks for 100 rows, then only what is left below 2000, and none at 2000",
        arguments: [(1900, 100), (1901, 99), (1999, 1), (2000, nil)] as [(shown: Int, limit: Int?)]
    )
    func nextPageNearTheBound(shown: Int, limit: Int?) {
        let page = LibraryTrackPage(items: Self.tracks(shown), total: 5000)

        #expect(page.nextPage == limit.map { LibraryPageRequest(offset: shown, limit: $0) })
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
        await rig.detail.set(library: .success(Self.page(150)))
        let feature = SearchFeature(
            servers: SearchServers(
                catalog: CatalogServers(search: rig.search, detail: rig.detail),
                collection: CollectionServers(favorites: rig.favorites, library: rig.library)),
            device: SearchDevice(playback: rig.playback, clock: rig.clock),
            reporting: SearchReporting(signals: seen.signals, makeEventID: { Rig.eventID }))
        let model = feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await model.load()
        let library = try #require(model.library.tracks)
        await rig.detail.set(library: .failure(.offline))

        await library.rowAppeared("u99")

        #expect(
            library.view.shownEnd
                == .retry("Couldn't load more. You seem to be offline. Try again."))
        #expect(library.view.shownIDs == Self.ids(100))
        #expect(seen.reports.isEmpty)
    }

    @Test("a last row that appears behind a look again that leaves no next page ends with nothing")
    func lastRowBehindAFinalLookAgain() async throws {
        let (model, library) = try await shownLibrary(Self.page(150))
        let gate = Gate()
        await rig.detail.holdLibrary(behind: gate)
        await rig.detail.set(library: .success(Self.page(100)))
        let asked = await libraryReads()

        let looking = Task { await model.refresh() }
        try await rig.detail.log.waitForCalls(asked + 1, matching: isLibrary)
        let paging = Task { await library.rowAppeared("u99") }
        try await eventually { library.view.shownEnd == .loading("Loading…") }
        await gate.open()
        await ended(looking)
        await ended(paging)

        #expect(library.view.shownEnd == .nothing)
        #expect(library.view.shownIDs == Self.ids(100))
        #expect(await libraryReads() == asked + 1)
    }

    private static let mostPagesToTheCap = 21

    fileprivate static func tracks(_ count: Int) -> [LibraryTrack] {
        (0..<count).map {
            LibraryTrack(
                id: "u\($0)", title: "Song", artist: "Daft Punk", album: nil, durationSeconds: nil,
                status: .ready)
        }
    }
}

extension LibraryPagingTests {
    @Test("the last row appearing again while its page loads sends no second read")
    func lastRowWhileItsPageLoads() async throws {
        let (_, library) = try await shownLibrary(Self.page(250))
        let gate = Gate()
        await rig.detail.holdLibrary(behind: gate)
        let asked = await libraryReads()

        let first = Task { await library.rowAppeared("u99") }
        try await rig.detail.log.waitForCalls(1 + asked, matching: isLibrary)
        let again = started { await library.rowAppeared("u99") }
        await gate.open()
        await ended(first)
        await ended(again)

        #expect(await libraryReads() == asked + 1)
        #expect(library.view.shownIDs == Self.ids(200))
    }

    @Test(
        "a last row that appears with no next page sends nothing, even if the look again finds one")
    func lastRowWithoutNextPage() async throws {
        let (screen, library) = try await shownLibrary(Self.page(100))
        let gate = Gate()
        await rig.detail.holdLibrary(behind: gate)
        await rig.detail.set(library: .success(Self.page(250)))
        let asked = await libraryReads()

        let looking = Task { await screen.refresh() }
        try await rig.detail.log.waitForCalls(1 + asked, matching: isLibrary)
        let appearing = started { await library.rowAppeared("u99") }
        await gate.open()
        await ended(looking)
        await ended(appearing)

        #expect(await libraryReads() == asked + 1)
        #expect(library.view.shownIDs == Self.ids(100))
    }

    @Test("a row that appears while nothing is shown sends nothing, even once the first page shows")
    func rowWithNothingShown() async throws {
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(library: .success(Self.page(250)))
        let gate = Gate()
        await rig.detail.holdLibrary(behind: gate)
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))

        let loading = Task { await model.load() }
        try await rig.detail.log.waitForCalls(1, matching: isLibrary)
        let library = try #require(model.library.tracks)
        let appearing = started { await library.rowAppeared("u99") }
        await gate.open()
        await ended(loading)
        await ended(appearing)

        #expect(await libraryReads() == 1)
        #expect(library.view.shownIDs == Self.ids(100))
    }

    @Test("a look again after a next page rereads every shown row, so none drop off")
    func lookAgainKeepsTheShownRows() async throws {
        let (screen, library) = try await shownLibrary(Self.page(250))
        await ended { await library.rowAppeared("u99") }

        await ended { await screen.refresh() }

        #expect(library.view.shownIDs == Self.ids(200))
        #expect(library.view.shownEnd == .nothing)
    }

    @Test(
        "a look again clears a failed next page when no next page is left, and keeps it while one is",
        arguments: [
            (total: 100, end: .nothing),
            (total: 250, end: .retry("Couldn't load more. You seem to be offline. Try again.")),
        ] as [(total: Int, end: LibraryListEnd)])
    func lookAgainSettlesAFailedNextPage(total: Int, end: LibraryListEnd) async throws {
        let (screen, library) = try await shownLibrary(Self.page(250))
        await rig.detail.set(library: .failure(.offline))
        await ended { await library.rowAppeared("u99") }
        await rig.detail.set(library: .success(Self.page(total)))

        await ended { await screen.refresh() }
        let shownEnd = library.view.shownEnd
        let asked = await libraryReads()
        await ended { await library.retryNextPage() }

        #expect(shownEnd == end)
        #expect(await libraryReads() == asked + (end == .nothing ? 0 : 1))
    }

    @Test("a next page cancelled while it waits for its turn leaves the list end as it was")
    func cancelledNextPageLeavesTheEnd() async throws {
        let (screen, library) = try await shownLibrary(Self.page(250))
        let gate = Gate()
        await rig.detail.holdLibrary(behind: gate)
        let asked = await libraryReads()

        let looking = Task { await screen.refresh() }
        try await rig.detail.log.waitForCalls(1 + asked, matching: isLibrary)
        let paging = Task { await library.rowAppeared("u99") }
        try await eventually { library.view.shownEnd == .loading("Loading…") }
        paging.cancel()
        await ended(paging)
        let endAfterCancel = library.view.shownEnd
        await gate.open()
        await ended(looking)
        let readsBefore = await libraryReads()
        await ended { await library.rowAppeared("u99") }

        #expect(endAfterCancel == .nothing)
        #expect(await libraryReads() == readsBefore + 1)
    }

    @Test(
        "a next page waiting behind a look again that leaves no next page shows loading until it ends"
    )
    func waitingNextPageShowsLoading() async throws {
        let (screen, library) = try await shownLibrary(Self.page(250))
        let first = Gate()
        await rig.detail.holdLibrary(behind: first)
        await rig.detail.set(library: .success(Self.page(100)))
        let asked = await libraryReads()
        let looking = Task { await screen.refresh() }
        try await rig.detail.log.waitForCalls(1 + asked, matching: isLibrary)
        let second = Gate()
        await rig.detail.holdLibrary(behind: second)
        let tracksAsked = await rig.detail.log.count(matching: isAlbumTracks)
        let lookingAgain = started { await screen.refresh() }
        try await rig.detail.log.waitForCalls(tracksAsked + 1, matching: isAlbumTracks)
        let paging = Task { await library.rowAppeared("u99") }
        try await eventually { library.view.shownEnd == .loading("Loading…") }

        await first.open()
        await ended(looking)
        try await rig.detail.log.waitForCalls(2 + asked, matching: isLibrary)
        let countAfterLook = library.view.shownCount
        let endAfterLook = library.view.shownEnd
        await second.open()
        await ended(lookingAgain)
        await ended(paging)

        #expect(countAfterLook == "100 songs in your library")
        #expect(endAfterLook == .loading("Loading…"))
        #expect(library.view.shownEnd == .nothing)
    }

    private func shownLibrary(
        _ page: LibraryTrackPage
    ) async throws -> (AlbumDetailModel, LibraryTracks) {
        let album = Fixture.album("a1")
        await rig.search.onSearch { _ in Fixture.page([album]) }
        await rig.detail.set(library: .success(page))
        let model = rig.feature.makeAlbumDetail(try #require(DetailTarget(hit: album)))
        await ended { await model.load() }
        return (model, try #require(model.library.tracks))
    }

    private func libraryReads() async -> Int {
        await rig.detail.log.count(matching: isLibrary)
    }

    private static func ids(_ count: Int) -> [TrackID] {
        (0..<count).map { TrackID("u\($0)") }
    }

    private static func page(_ count: Int) -> LibraryTrackPage {
        LibraryTrackPage(items: tracks(count), total: count)
    }
}

@Sendable private func isLibrary(_ call: FakeDetailServer.Call) -> Bool {
    guard case .library = call else { return false }
    return true
}

@Sendable private func isAlbumTracks(_ call: FakeDetailServer.Call) -> Bool {
    guard case .albumTracks = call else { return false }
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
