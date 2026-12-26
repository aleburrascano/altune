import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("A person submits and clears a search, and the newest search wins", .timeLimit(.minutes(1)))
struct SearchModelTests: SearchModelSuite {
    let rig = Rig()

    @Test("submitting searches, records the search and shows it in the recent searches")
    func submitRecords() async {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])
        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }

        await model.submit("  daft   punk ")

        #expect(model.text == "daft punk")
        #expect(await searches() == [find("daft punk")])
        #expect(await rig.search.log.calls.contains(.record("daft punk")))
        #expect(
            model.recent.list
                == .entries([HistoryEntry(query: "daft punk")]))
        #expect(model.results?.view == .results)
    }

    @Test("picking a recent search searches it at once and records it again")
    func pickRecentSearch() async throws {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])
        await rig.search.onHistory {
            [HistoryEntry(query: "get lucky"), HistoryEntry(query: "daft punk")]
        }
        await model.appear()
        guard case .entries(let entries) = model.recent.list else {
            Issue.record("the recent searches are not listed")
            return
        }

        await model.pick(recent: entries[1])

        #expect(model.text == "daft punk")
        #expect(await searches() == [find("daft punk")])
        #expect(await rig.search.log.calls.contains(.record("daft punk")))
        #expect(model.results?.view == .results)
    }

    @Test("submitting text that is too short does nothing")
    func submitTooShort() async {
        let model = rig.searchModel()

        await model.submit(" a ")

        #expect(await rig.search.log.calls.isEmpty)
    }

    @Test("typing waits one pause, then asks for results and unreleased songs alone")
    func typingAsksNoSuggestions() async throws {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])

        model.edit("daft punk")
        try await rig.clock.waitForSleepers(1)
        await Task.yield()
        let pauses = rig.clock.pendingDeadlines.count
        rig.clock.advance(by: 0.3)
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })
        await model.settled()

        let calls = await rig.search.log.calls
        let asked = calls.filter { !$0.isUnreleased }
        #expect(pauses == 1)
        #expect(calls.filter(\.isUnreleased).count == 1)
        #expect(asked.count == 1)
        #expect(asked.map { $0 == find("daft punk") } == [true])
    }

    @Test("clearing empties the box and the results")
    func clearing() async {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])
        await model.submit("daft")

        model.clear()

        #expect(model.text == "")
        #expect(model.results == nil)
    }

    @Test("a newer search replaces one that is still waiting for its answer")
    func newerSearchWins() async throws {
        let model = rig.searchModel()
        let gate = Gate()
        await rig.search.onSearch { request in
            if request.query.text == "first" { await gate.pass() }
            return Fixture.page([Fixture.track(request.query.text)], query: request.query.text)
        }

        let first = Task { await model.submit("first") }
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })
        await ended { await model.submit("second") }
        await gate.open()
        await first.finished()

        #expect(model.results?.query == "second")
        #expect(model.results?.plainResults == [Fixture.track("second")])
    }

    @Test("a newer search stops the older one's request, so its late answer is never listed")
    func newerSearchStopsTheOlder() async throws {
        let seen = Seen()
        let model = rig.feature(signals: seen.signals).makeSearchModel()
        let gate = Gate()
        let answer: SearchAnswer<SearchRequest, SearchPage> = { request in
            if request.query.text == "first" {
                await gate.pass()
                guard !Task.isCancelled else { return .failure(.cancelled) }
            }
            return .success(
                Fixture.page([Fixture.track(request.query.text)], query: request.query.text) {
                    $0.searchID = SearchID("\(request.query.text)-id")
                })
        }
        await rig.search.onSearch(answer)

        let first = Task { await model.submit("first") }
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })
        await ended { await model.submit("second") }
        await gate.open()
        await ended(first)

        #expect(seen.listed.map(\.searchID) == ["second-id"])
        #expect(model.results?.plainResults == [Fixture.track("second")])
    }

    @Test("a newer search stops polling the older one and polls its own downloads")
    func newerSearchPollsItsOwnDownloads() async throws {
        let model = rig.searchModel()
        await rig.search.onSearch { request in
            Fixture.page(
                [Fixture.track(request.query.text, owned: Fixture.owned(.pending))],
                query: request.query.text)
        }
        await model.submit("first")
        let left = try #require(model.results)
        try await rig.clock.waitForSleepers(1)

        await model.submit("second")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 5)
        try await rig.search.log.waitForCalls(3, matching: { $0.isSearch })
        model.disappear()

        #expect(
            await searches() == [find("first"), find("second"), find("second")])
        withExtendedLifetime(left) {}
    }
}
