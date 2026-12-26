import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Testing

@MainActor
@Suite("Results look again while a download runs", .timeLimit(.minutes(1)))
struct ResultsRefreshTests {
    let rig = Rig()

    private func results(for query: String = "daft") async throws -> (SearchModel, ResultsModel) {
        let screen = rig.searchModel()
        await ended { await screen.submit(query) }
        return (screen, try #require(screen.results))
    }

    @Test("a download is looked at for 3 minutes, and a look again starts the 3 minutes over")
    func pollStopsAfterItsBudget() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let (screen, model) = try await results()

        for _ in 0..<36 {
            try await rig.clock.waitForSleepers(1)
            rig.clock.advance(by: 5)
        }
        let firstEnd = try await pollEndsOrPausesAgain(model)
        let looked = await rig.search.log.calls.filter(\.isSearch).count

        try #require(firstEnd == .ended)
        try #require(looked == 37)
        try #require(rig.clock.pendingDeadlines.isEmpty)
        await ended { await screen.refresh() }
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines.count == 1)
    }

    @Test("a download look stopped during its pause looks no more")
    func pollStoppedInItsPause() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let (screen, model) = try await results()
        try await rig.clock.waitForSleepers(1)
        let before = await rig.search.log.calls.filter(\.isSearch).count

        let ending = Task { await model.waitForPollingToEnd() }
        await Task.yield()
        screen.disappear()
        await ended(ending)

        #expect(await rig.search.log.calls.filter(\.isSearch).count == before)
    }

    @Test("a wait for the download look that is cancelled stops the look")
    func cancelledWaitStopsTheLook() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let (_, model) = try await results()
        try await rig.clock.waitForSleepers(1)

        let waiting = Task { await model.waitForPollingToEnd() }
        waiting.cancel()
        await Task {}.value

        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("a second look again while one is running sends nothing")
    func refreshOnce() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let (screen, _) = try await results()
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([Fixture.track("t1")])
        }

        let looking = Task { await screen.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        await ended { await screen.refresh() }
        await gate.open()
        await ended(looking)

        #expect(await rig.search.log.calls.filter(\.isSearch).count == 2)
    }

    @Test("a pull that fails says so with what to do, and the next pull that works clears it")
    func failedPullSaysSo() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let (screen, model) = try await results()
        await rig.search.onSearch { _ in .failure(.refused(.server)) }

        await ended { await screen.refresh() }
        let failed = model.refreshFailure
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await ended { await screen.refresh() }
        screen.disappear()

        #expect(
            failed == "Couldn't refresh. The server had a problem. Pull down to try again.")
        #expect(model.refreshFailure == nil)
    }

    @Test("a look while a download runs that fails says so, and the next look that works clears it")
    func failedPollSaysSo() async throws {
        let pending = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        let (screen, model) = try await results()
        await rig.search.onSearch { _ in .failure(.refused(.server)) }

        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 5)
        try await eventually { model.refreshFailure != nil }
        let failed = model.refreshFailure
        await rig.search.onSearch { _ in Fixture.page([pending]) }
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 5)
        try await eventually { model.refreshFailure == nil }
        screen.disappear()

        #expect(
            failed == "Couldn't refresh. The server had a problem. Pull down to try again.")
    }

    @Test("a pull on failed results shows them loading until the find answers")
    func pullOnFailedResultsLoads() async throws {
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        let (screen, model) = try await results()
        try #require(model.view != .loading && model.view != .results)
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([Fixture.track("t1")])
        }

        let pulling = Task { await screen.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let during = model.view
        await gate.open()
        await ended(pulling)

        #expect(during == .loading)
        #expect(model.view == .results)
    }

    @Test("a pull before any search reads the recent searches again")
    func pullWithoutResultsReadsRecent() async {
        let model = rig.searchModel()

        await ended { await model.refresh() }

        #expect(await rig.search.log.calls == [.history])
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
