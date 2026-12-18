import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneStrings
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct ResultsModelTests {
    let rig = Rig()

    private func results(for query: String = "daft") async -> ResultsModel? {
        let model = rig.searchModel()
        await model.submit(query)
        return model.results
    }

    @Test("results show as loading until the first page arrives")
    func loadingThenResults() async throws {
        let model = rig.searchModel()
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([Fixture.track("t1")])
        }

        let submit = Task { await model.submit("daft") }
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })
        #expect(model.results?.view == .loading)
        await gate.open()
        await submit.value

        #expect(model.results?.view == .results)
    }

    @Test("the first page asks for 20 results of every kind, without saving the search")
    func firstRequest() async {
        await rig.search.onSearch { _ in Fixture.page([]) }

        _ = await results()

        let requests = await rig.search.log.calls.filter(\.isSearch)
        #expect(requests == [.search(SearchRequest(query: "daft", offset: 0, limit: 20))])
    }

    @Test("a search with no matches is an empty result, not an error")
    func empty() async {
        await rig.search.onSearch { _ in Fixture.page([]) }

        let model = await results()

        #expect(model?.view == .empty)
        #expect(model?.hits.isEmpty == true)
        #expect(model?.hasMorePages == false)
    }

    @Test("one result is shown and there is no next page")
    func oneResult() async {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }

        let model = await results()

        #expect(model?.view == .results)
        #expect(model?.hits == [Fixture.track("t1")])
        #expect(model?.hasMorePages == false)
    }

    @Test(
        "a search the server cannot answer is an error that says why",
        arguments: [
            (
                RequestFailure.refused(.server),
                "Couldn't search. The server had a problem. Try again."
            ),
            (.timedOut, "Couldn't search. The server took too long to answer. Try again."),
            (.offline, "Couldn't search. You seem to be offline. Try again."),
            (
                .refused(.rateLimited),
                "Couldn't search. Too many requests. Wait a moment. Try again."
            ),
            (.refused(.rejected), "Couldn't search. Something went wrong. Try again."),
        ]
    )
    func failure(failure: RequestFailure, text: String) async {
        await rig.search.onSearch { _ in .failure(failure) }

        let model = await results()

        #expect(model?.view == .error(failure))
        #expect(Strings.Search.Results.Search.failed(reason: failure.reason) == text)
    }

    @Test("a failed search is tried again from the error")
    func retry() async {
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        let model = await results()
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }

        await model?.reload()

        #expect(model?.view == .results)
    }

    @Test("a first page with more behind it offers the next one, which continues the same search")
    func loadsMore() async {
        let first = Fixture.page(
            [Fixture.track("t1"), Fixture.track("t2")], hasMore: true, searchID: "s-1")
        let second = Fixture.page([Fixture.track("t3")], offset: 2, hasMore: false, searchID: "s-1")
        await rig.search.onSearch { $0.offset == 0 ? first : second }
        let model = await results()
        #expect(model?.hasMorePages == true)

        await model?.loadMore()

        #expect(model?.hits.map(\.title) == ["Song t1", "Song t2", "Song t3"])
        #expect(model?.hasMorePages == false)
        let requests = await rig.search.log.calls.filter(\.isSearch)
        #expect(
            requests.last
                == .search(SearchRequest(query: "daft", offset: 2, limit: 20, searchID: "s-1")))
    }

    @Test("a page that cannot be loaded keeps the results and can be loaded again")
    func loadMoreFails() async {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true)
        let second = Fixture.page([Fixture.track("t2")], offset: 1)
        await rig.search.onSearch { $0.offset == 0 ? first : second }
        let model = await results()
        await rig.search.onSearch { request in
            if request.offset == 0 { return .success(first) }
            return .failure(.refused(.server))
        }

        await model?.loadMore()

        #expect(model?.hits.count == 1)
        #expect(
            model?.morePages
                == .failed("Couldn't load more results. The server had a problem. Try again."))
        await rig.search.onSearch { $0.offset == 0 ? first : second }
        await model?.loadMore()
        #expect(model?.hits.count == 2)
        #expect(model?.morePages == .idle)
    }

    @Test("a second load of the next page while one is running sends nothing")
    func loadMoreOnce() async throws {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true)
        await rig.search.onSearch { _ in first }
        let model = await results()
        let gate = Gate()
        await rig.search.onSearch { request in
            if request.offset > 0 { await gate.pass() }
            return Fixture.page([Fixture.track("t2")], offset: 1)
        }

        let loading = Task { await model?.loadMore() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        await model?.loadMore()
        await gate.open()
        await loading.value

        #expect(await rig.search.log.calls.filter(\.isSearch).count == 2)
    }

    @Test("a server that says there is more but sends nothing ends the list")
    func moreWithNothingEndsTheList() async {
        await rig.search.onSearch { _ in Fixture.page([], hasMore: true) }

        let model = await results()

        #expect(model?.hasMorePages == false)
    }

    @Test(
        "a result of a kind the app does not show is kept as a plain hit, and kinds filter on the device"
    )
    func filtersByKind() async {
        let other = Hit(kind: .other, title: "A playlist")
        await rig.search.onSearch { _ in
            Fixture.page([Fixture.track("t1"), Fixture.album("a1"), Fixture.artist("r1"), other])
        }
        let model = await results()

        model?.select(.album)
        #expect(model?.hits.ofKind(.album) == [Fixture.album("a1")])
        #expect(model?.filter == .album)
        #expect(model?.hits.count == 4)
    }

}

extension ResultsModelTests {
    @Test("the unreleased hits are asked for the same query and shown beside the results")
    func unreleased() async {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let leak = UnreleasedHit(identityKey: "leak-1", title: "Leak")
        await rig.search.onUnreleased { _ in [leak] }

        let model = await results()

        #expect(model?.unreleased.state == .loaded([leak]))
        #expect(await rig.search.log.calls.contains(.unreleased("daft")))
    }

    @Test("unreleased hits that cannot be loaded do not take the results with them")
    func unreleasedFails() async {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await rig.search.onUnreleased { _ in .failure(.refused(.server)) }

        let model = await results()

        #expect(model?.unreleased.state == .failed(.refused(.server)))
        #expect(model?.view == .results)
    }

    @Test("a correction is offered with the original query")
    func correction() async {
        let page = SearchPage(
            query: "daft punk", correctedQuery: "daft punk", originalQuery: "dafft punk",
            results: [Fixture.track("t1")])
        await rig.search.onSearch { _ in page }

        let model = await results(for: "dafft punk")

        #expect(model?.correction == Correction(page: page))
        #expect(model?.correction?.original == "dafft punk")
    }

    @Test("a partial answer is announced as possibly missing results")
    func partial() async {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")], partial: true) }

        let model = await results()

        #expect(model?.announcement == "1 result. Some results may be missing")
    }

    @Test(
        "the announcement names the state",
        arguments: [
            (SearchView.idle, 0, "" as String),
            (.loading, 0, ""),
            (.error(.offline), 0, "Search failed"),
            (.empty, 0, "No matches"),
            (.results, 1, "1 result"),
            (.results, 7, "7 results"),
        ]
    )
    func announcement(view: SearchView, count: Int, text: String) {
        #expect(view.announcement(count: count, isPartial: false) == text)
    }

    @Test("results that are still downloading are looked at again every five seconds until done")
    func pollsWhileAcquiring() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        let ready = Fixture.track("t1", owned: Fixture.owned(.ready))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let model = await results()
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines == [Rig.start.addingTimeInterval(5)])
        await rig.search.onSearch { _ in Fixture.page([ready]) }

        rig.clock.advance(by: 5)
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        await model?.waitForPollingToEnd()

        #expect(model?.hits == [ready])
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("a look that fails keeps the results on screen and keeps looking")
    func pollFailureKeepsResults() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let model = await results()
        try await rig.clock.waitForSleepers(1)
        await rig.search.onSearch { _ in .failure(.timedOut) }

        rig.clock.advance(by: 5)
        try await rig.clock.waitForSleepers(1)

        #expect(model?.view == .results)
        #expect(model?.hits == [pending])
    }

    @Test("results with nothing downloading are not looked at again")
    func noPollWhenNothingIsDownloading() async {
        await rig.search.onSearch { _ in
            Fixture.page([Fixture.track("t1", owned: Fixture.owned(.ready))])
        }

        _ = await results()

        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("leaving the screen stops the looking and coming back resumes it")
    func pollingFollowsTheScreen() async throws {
        let model = rig.searchModel()
        await rig.search.onSearch { _ in
            Fixture.page([Fixture.track("t1", owned: Fixture.owned(.pending))])
        }
        await model.submit("daft")
        try await rig.clock.waitForSleepers(1)

        model.disappear()
        #expect(rig.clock.pendingDeadlines.isEmpty)
        await model.appear()
        try await rig.clock.waitForSleepers(1)

        #expect(rig.clock.pendingDeadlines.count == 1)
    }

    @Test("saving a track from the results shows it downloading once the server has it")
    func saveRefreshesResults() async {
        let model = rig.searchModel()
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        await model.submit("daft")
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([saved]) }

        await model.rows.save(hit)

        #expect(model.results?.hits == [saved])
    }

    @Test("a save that fails still looks at the results again, so they match the server")
    func failedSaveRefreshesResults() async {
        let model = rig.searchModel()
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await model.submit("daft")
        await rig.library.fail(with: .refused(.server))

        await model.rows.save(Fixture.track("t1"))

        #expect(await rig.search.log.calls.filter(\.isSearch).count == 2)
        #expect(model.rows.failure != nil)
    }
}

extension ResultsModelTests {
    @Test("a look again reads as many pages as were shown, in order")
    func refreshReadsEveryShownPage() async throws {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1")
        let second = Fixture.page([Fixture.track("t2")], offset: 1, searchID: "s-1")
        await rig.search.onSearch { $0.offset == 0 ? first : second }
        let model = try #require(await results())
        await model.loadMore()

        await model.refresh()

        #expect(model.hits.map(\.title) == ["Song t1", "Song t2"])
        let offsets = await rig.search.log.calls.compactMap { call -> Int? in
            if case .search(let request) = call { return request.offset }
            return nil
        }
        #expect(offsets == [0, 1, 0, 1])
    }

    @Test("a page loaded while a look again is running is kept when the look ends")
    func refreshKeepsAPageLoadedMeanwhile() async throws {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1")
        let second = Fixture.page([Fixture.track("t2")], offset: 1, searchID: "s-1")
        await rig.search.onSearch { $0.offset == 0 ? first : second }
        let model = try #require(await results())
        let gate = Gate()
        await rig.search.onSearch { request in
            guard request.offset == 0 else { return second }
            await gate.pass()
            return first
        }

        let looking = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        await model.loadMore()
        #expect(model.hits.count == 2)
        await gate.open()
        await looking.value

        withKnownIssue("ResultsModel.refresh replaces the pages and drops one loaded meanwhile") {
            #expect(model.hits.map(\.title) == ["Song t1", "Song t2"])
        }
    }
}
