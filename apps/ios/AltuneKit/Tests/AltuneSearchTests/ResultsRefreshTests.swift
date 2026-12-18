import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Testing

@MainActor
@Suite("Results look again while a download runs", .timeLimit(.minutes(1)))
struct ResultsRefreshTests {
    let rig = Rig()

    private func results(for query: String = "daft") async -> ResultsModel? {
        let model = rig.searchModel()
        await model.submit(query)
        return model.results
    }

    @Test("a download is looked at for 3 minutes, and a look again starts the 3 minutes over")
    func pollStopsAfterItsBudget() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let model = try #require(await results())

        for _ in 0..<36 {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: 5)
        }
        await model.waitForPollingToEnd()
        let looked = await rig.search.log.calls.filter(\.isSearch).count

        #expect(looked == 37)
        #expect(rig.clock.pendingDeadlines.isEmpty)
        await model.refresh()
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines.count == 1)
    }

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
        await looking.finished()

        #expect(model.hits.map(\.title) == ["Song t1", "Song t2"])
    }

    @Test("a look while a download runs asks again only for the pages that hold it")
    func pollAsksOnlyDownloadingPages() async throws {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1")
        let pending = Fixture.track("t2", owned: Fixture.owned(.pending))
        let second = Fixture.page([pending], offset: 1, searchID: "s-1")
        await rig.search.onSearch { $0.offset == 0 ? first : second }
        let model = try #require(await results())
        await model.loadMore()
        model.resumePolling()

        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 5)
        try await rig.search.log.waitForCalls(3, matching: { $0.isSearch })
        model.stopPolling()

        let offsets = await rig.search.log.calls.compactMap { call -> Int? in
            if case .search(let request) = call { return request.offset }
            return nil
        }
        #expect(offsets == [0, 1, 1])
    }

    @Test("a second look again while one is running sends nothing")
    func refreshOnce() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let model = try #require(await results())
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([Fixture.track("t1")])
        }

        let looking = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        await model.refresh()
        await gate.open()
        await looking.finished()

        #expect(await rig.search.log.calls.filter(\.isSearch).count == 2)
    }
}
