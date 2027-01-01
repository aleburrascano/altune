import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("Results come from one find and say when they fail", .timeLimit(.minutes(1)))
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
        try #require(model.results?.view == .loading)
        await gate.open()
        await submit.finished()

        #expect(model.results?.view == .results)
    }

    @Test("results are one find of the query alone, and a refresh asks that one find again")
    func oneFind() async {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let model = rig.searchModel()
        await model.submit("daft")

        await model.refresh()

        let requests = await rig.search.log.calls.filter(\.isSearch)
        #expect(requests.map { $0 == .search(SearchRequest(query: "daft")) } == [true, true])
    }

    @Test("a search with no matches is an empty result, not an error")
    func empty() async {
        await rig.search.onSearch { _ in Fixture.page([]) }

        let model = await results()

        #expect(model?.view == .empty)
        #expect(model?.plainResults == [])
    }

    @Test("one result is shown")
    func oneResult() async {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }

        let model = await results()

        #expect(model?.view == .results)
        #expect(model?.plainResults == [Fixture.track("t1")])
    }

    @Test("a page with sections or a top result lists none of its results as plain results")
    func noPlainResultsBesideSectionsOrTop() async {
        let sectioned = Fixture.page([Fixture.track("t1")], query: "daft") {
            $0.sections = [HitSection(kind: .track, hasMore: false, items: [Fixture.track("t2")])]
        }
        let topped = Fixture.page([Fixture.track("t1")], query: "punk") {
            $0.topResult = Fixture.artist("r1")
        }
        await rig.search.onSearch { $0.query == "daft" ? sectioned : topped }

        let withSections = await results(for: "daft")
        let withTop = await results(for: "punk")

        #expect(withSections?.view == .results)
        #expect(withSections?.plainResults == [])
        #expect(withTop?.view == .results)
        #expect(withTop?.plainResults == [])
    }

    @Test("a search the server cannot answer is an error that says why")
    func failure() async {
        await rig.search.onSearch { _ in .failure(.refused(.server)) }

        let model = await results()

        #expect(model?.view == .error("Couldn't search. The server had a problem. Try again."))
    }

    @Test("a failed search is announced only by its error notice, so VoiceOver hears it once")
    func failureAnnouncement() async {
        await rig.search.onSearch { _ in .failure(.refused(.server)) }

        let model = await results()

        #expect(model?.announcement == "")
    }

    @Test("a failed search is tried again from the error")
    func retry() async {
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        let model = await results()
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }

        await model?.reload()

        #expect(model?.view == .results)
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

        #expect(
            model?.plainResults == [
                Fixture.track("t1"), Fixture.album("a1"), Fixture.artist("r1"), other,
            ])
        #expect(model?.filteredHits == [Fixture.album("a1")])
        #expect(model?.filter == .album)
        #expect(model?.announcement == "4 results")
    }

}

extension ResultsModelTests {
    @Test("the unreleased hits are asked for the same query and shown beside the results")
    func unreleased() async {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let leak = UnreleasedHit(identityKey: "leak-1", title: "Leak")
        await rig.search.onUnreleased { _ in [leak] }

        let model = await results()

        #expect(model?.unreleasedList == .rows([leak]))
        #expect(await rig.search.log.calls.contains(.unreleased("daft")))
    }

    @Test("unreleased hits that cannot be loaded do not take the results with them")
    func unreleasedFails() async {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await rig.search.onUnreleased { _ in .failure(.refused(.server)) }

        let model = await results()

        #expect(
            model?.unreleasedList
                == .failed("Unreleased songs aren't available right now. Try again in a moment."))
        #expect(model?.view == .results)
    }

    @Test(
        "a search announces nothing while idle, loading or failed, and says no matches or its count",
        arguments: [
            (SearchView.idle, 0, "" as String),
            (.loading, 0, ""),
            (.error("Couldn't search."), 0, ""),
            (.empty, 0, "No matches"),
            (.results, 0, "0 results"),
            (.results, 1, "1 result"),
            (.results, 7, "7 results"),
        ]
    )
    func announcement(view: SearchView, count: Int, text: String) {
        #expect(view.announcement(count: count) == text)
    }

    @Test("results that are still downloading are looked at again every five seconds until done")
    func pollsWhileAcquiring() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        let ready = Fixture.track("t1", owned: Fixture.owned(.ready))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let model = await results()
        try await rig.clock.waitForSleepers(1)
        try #require(rig.clock.pendingDeadlines == [Rig.start.addingTimeInterval(5)])
        await rig.search.onSearch { _ in Fixture.page([ready]) }

        rig.clock.advance(by: 5)
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        await ended { await model?.waitForPollingToEnd() }

        #expect(model?.plainResults == [ready])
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
        #expect(model?.plainResults == [pending])
    }

    @Test("results with nothing downloading are not looked at again")
    func noPollWhenNothingIsDownloading() async {
        await rig.search.onSearch { _ in
            Fixture.page([Fixture.track("t1", owned: Fixture.owned(.ready))])
        }
        _ = await results()

        rig.clock.advance(by: 5)

        #expect(await rig.search.log.calls.filter(\.isSearch).count == 1)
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
        try #require(rig.clock.pendingDeadlines.isEmpty)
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

        #expect(model.results?.plainResults == [saved])
    }

    @Test("a save that fails still looks at the results again, so they match the server")
    func failedSaveRefreshesResults() async {
        let model = rig.searchModel()
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await model.submit("daft")
        await rig.library.fail(with: .refused(.server))
        let fresh = Fixture.track("t1") { $0.title = "Read again" }
        await rig.search.onSearch { _ in Fixture.page([fresh]) }

        let hit = Fixture.track("t1")

        await model.rows.save(hit)

        #expect(model.results?.plainResults == [fresh])
        #expect(
            model.rows.row(for: hit, at: 0).error
                == "Couldn't save. The server had a problem. Try again.")
    }
}
