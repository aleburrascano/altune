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
        await ended { await model.submit(query) }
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
        let firstEnd = try await pollEndsOrPausesAgain(model)
        let looked = await rig.search.log.calls.filter(\.isSearch).count

        #expect(firstEnd == .ended)
        #expect(looked == 37)
        #expect(rig.clock.pendingDeadlines.isEmpty)
        await ended { await model.refresh() }
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines.count == 1)
    }

    @Test("a download look stopped during its pause looks no more")
    func pollStoppedInItsPause() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let model = try #require(await results())
        try await rig.clock.waitForSleepers(1)
        let before = await rig.search.log.calls.filter(\.isSearch).count

        let ending = Task { await model.waitForPollingToEnd() }
        await Task.yield()
        model.stopPolling()
        await ended(ending)

        #expect(await rig.search.log.calls.filter(\.isSearch).count == before)
    }

    @Test("a wait for a download look that is cancelled ends the look, which looks no more")
    func cancelledWaitEndsTheLook() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let model = try #require(await results())
        try await rig.clock.waitForSleepers(1)
        let before = await rig.search.log.calls.filter(\.isSearch).count

        let waiting = Task { await model.waitForPollingToEnd() }
        waiting.cancel()
        let returned: Void? = await ended(waiting)
        let pausesLeft = rig.clock.pendingDeadlines
        rig.clock.advance(by: AcquisitionBudget.intervalSeconds)
        await ended { await model.waitForPollingToEnd() }

        #expect(returned != nil)
        #expect(pausesLeft.isEmpty)
        #expect(await rig.search.log.calls.filter(\.isSearch).count == before)
    }

    @Test("a look again reads as many pages as were shown, in order")
    func refreshReadsEveryShownPage() async throws {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1")
        let second = Fixture.page([Fixture.track("t2")], offset: 1, searchID: "s-1")
        await rig.search.onSearch { $0.offset == 0 ? first : second }
        let model = try #require(await results())
        await ended { await model.loadMore() }

        await ended { await model.refresh() }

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
        let paging = Task { await model.loadMore() }
        try await eventually { model.waitingReads == 1 || model.hits.count == 2 }
        await gate.open()
        await ended(looking)
        await ended(paging)

        #expect(model.hits.map(\.title) == ["Song t1", "Song t2"])
    }

    @Test("a look while a download runs asks again only for the pages that hold it")
    func pollAsksOnlyDownloadingPages() async throws {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1")
        let pending = Fixture.track("t2", owned: Fixture.owned(.pending))
        let second = Fixture.page([pending], offset: 1, searchID: "s-1")
        await rig.search.onSearch { $0.offset == 0 ? first : second }
        let model = try #require(await results())
        await ended { await model.loadMore() }
        model.followAcquisitions()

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
        await ended { await model.refresh() }
        await gate.open()
        await ended(looking)

        #expect(await rig.search.log.calls.filter(\.isSearch).count == 2)
    }

    @Test("a pull that fails says so with what to do, and the next pull that works clears it")
    func failedPullSaysSo() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let model = try #require(await results())
        await rig.search.onSearch { _ in .failure(.refused(.server)) }

        await ended { await model.refresh() }
        let failed = model.refreshFailure
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await ended { await model.refresh() }
        model.stopPolling()

        #expect(
            failed == "Couldn't refresh. The server had a problem. Pull down to try again.")
        #expect(model.refreshFailure == nil)
    }

    @Test("a look while a download runs that fails says so, and the next look that works clears it")
    func failedPollSaysSo() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let model = try #require(await results())
        await rig.search.onSearch { _ in .failure(.refused(.server)) }

        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 5)
        try await eventually { model.refreshFailure != nil }
        let failed = model.refreshFailure
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 5)
        try await eventually { model.refreshFailure == nil }
        model.stopPolling()

        #expect(
            failed == "Couldn't refresh. The server had a problem. Pull down to try again.")
    }

    @Test("a pull before any search reads the recent searches again")
    func pullWithoutResultsReadsRecent() async {
        let model = rig.searchModel()

        await ended { await model.refresh() }

        #expect(await rig.search.log.calls == [.history])
    }

    @Test("a download look starts once, and goes on while it is wanted and has budget")
    func acquisitionLooks() {
        #expect(AcquisitionBudget.starts(isPolling: false, isAcquiring: true))
        #expect(!AcquisitionBudget.starts(isPolling: true, isAcquiring: true))
        #expect(!AcquisitionBudget.starts(isPolling: false, isAcquiring: false))
        #expect(AcquisitionBudget.continues(isCancelled: false, isAcquiring: true, looks: 0))
        #expect(!AcquisitionBudget.continues(isCancelled: true, isAcquiring: true, looks: 0))
        #expect(!AcquisitionBudget.continues(isCancelled: false, isAcquiring: false, looks: 0))
        #expect(
            AcquisitionBudget.continues(
                isCancelled: false, isAcquiring: true, looks: AcquisitionBudget.maximumLooks - 1))
        #expect(
            !AcquisitionBudget.continues(
                isCancelled: false, isAcquiring: true, looks: AcquisitionBudget.maximumLooks))
    }

    private func pollEndsOrPausesAgain(_ model: ResultsModel) async throws -> PollEnd {
        let ends = CallLog<PollEnd>()
        let ending = Task {
            await model.waitForPollingToEnd()
            await ends.record(.ended)
        }
        let pausing = Task {
            guard (try? await rig.clock.waitForSleepers(1)) != nil else { return }
            await ends.record(.pausedAgain)
        }
        try await ends.waitForCalls(1)
        pausing.cancel()
        ending.cancel()
        return try #require(await ends.calls.first)
    }
}

private enum PollEnd: Sendable, Equatable {
    case ended
    case pausedAgain
}
