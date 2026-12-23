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

    fileprivate static func tracks(_ count: Int) -> [LibraryTrack] {
        (0..<count).map {
            LibraryTrack(id: "u\($0)", title: "Song") {
                $0.artist = "Daft Punk"
                $0.status = .ready
            }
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
