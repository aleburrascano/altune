import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("A person types, submits and clears a search", .timeLimit(.minutes(1)))
struct SearchModelTests {
    let rig = Rig()

    private func answer(with hits: [Hit]) async {
        await rig.search.onSearch { request in Fixture.page(hits, query: request.query) }
    }

    @Test("typing commits once, after the pause, and does not put the search in the history")
    func typingCommitsAfterThePause() async throws {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])

        model.edit("da")
        model.edit("daf")
        model.edit("daft")
        try await rig.clock.waitForSleepers(2)
        #expect(model.committed == "")
        rig.clock.advance(by: 0.3)
        await model.settled()

        #expect(model.committed == "daft")
        #expect(model.results?.hits == [Fixture.track("t1")])
        let calls = await rig.search.log.calls
        #expect(calls.filter(\.isSearch).count == 1)
        #expect(!calls.contains(.record("daft")))
    }

    @Test("typing commits after exactly 300 ms of quiet, not at 299 ms")
    func pauseIsThreeHundredMilliseconds() async throws {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])
        model.edit("daft")
        try await rig.clock.waitForSleepers(2)

        rig.clock.advance(by: 0.299)
        let waitingAt299 = rig.clock.pendingDeadlines.count
        let committedAt299 = model.committed
        rig.clock.advance(by: 0.001)
        let waitingAt300 = rig.clock.pendingDeadlines.count
        rig.clock.advance(by: 1)
        await model.settled()

        #expect(waitingAt299 == 1)
        #expect(committedAt299 == "")
        #expect(waitingAt300 == 0)
        #expect(model.committed == "daft")
    }

    @Test("typed text is not rewritten while the person types")
    func typedTextIsKept() async throws {
        let model = rig.searchModel()
        await answer(with: [])

        model.edit("daft   punk ")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.3)
        await model.settled()

        #expect(model.text == "daft   punk ")
        #expect(model.committed == "daft punk")
    }

    @Test("one character is too short: the person is told and nothing is sent")
    func tooShort() async throws {
        let model = rig.searchModel()

        model.edit("d")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.3)
        await model.settled()

        #expect(model.hint == "Type at least 2 characters to search.")
        #expect(model.committed == "")
        #expect(model.results == nil)
        #expect(await rig.search.log.calls.isEmpty)
    }

    @Test("emptying the box clears the results")
    func emptyingClears() async throws {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])
        await model.submit("daft")

        model.edit("")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: 0.3)
        await model.settled()

        #expect(model.committed == "")
        #expect(model.results == nil)
        #expect(model.hint == nil)
    }

    @Test("suggestions arrive after a short pause and hide once the search is committed")
    func suggestions() async throws {
        let model = rig.searchModel()
        let found = [Suggestion(text: "daft punk", kind: .artist)]
        await rig.search.onSuggest { _ in found }
        await answer(with: [])

        model.edit("daf")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.12)
        await model.suggestionsSettled()
        #expect(model.suggestions == found)
        #expect(await rig.search.log.calls.contains(.suggest("daf")))

        rig.clock.advance(by: 0.3)
        await model.settled()
        #expect(model.suggestions.isEmpty)
    }

    @Test("a suggestion request is sent for the committable text, not for every key")
    func suggestionsAreDebounced() async throws {
        let model = rig.searchModel()

        model.edit("da")
        model.edit("daf")
        model.edit("daft")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.12)
        await model.suggestionsSettled()

        let suggested = await rig.search.log.calls.filter(\.isSuggest)
        #expect(suggested == [.suggest("daft")])
    }

    @Test("suggestions that cannot be fetched leave the box without any, and nothing breaks")
    func suggestionsFail() async throws {
        let model = rig.searchModel()
        await rig.search.onSuggest { _ in .failure(.timedOut) }

        model.edit("daf")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.12)
        await model.suggestionsSettled()

        #expect(model.suggestions.isEmpty)
    }

    @Test("submitting searches, records the search and shows it in the recent searches")
    func submitRecords() async {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])
        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }

        await model.submit("  daft   punk ")

        #expect(model.text == "daft punk")
        #expect(model.committed == "daft punk")
        #expect(await rig.search.log.calls.contains(.record("daft punk")))
        #expect(
            model.recent.entries
                == .loaded([HistoryEntry(query: "daft punk")]))
        #expect(model.results?.view == .results)
    }

    @Test("submitting text that is too short does nothing")
    func submitTooShort() async {
        let model = rig.searchModel()

        await model.submit(" a ")

        #expect(model.committed == "")
        #expect(await rig.search.log.calls.isEmpty)
    }

    @Test("a search that cannot be recorded still shows its results")
    func recordFails() async {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])
        await rig.search.onRecord { _ in .failure(.refused(.server)) }

        await model.submit("daft")

        #expect(model.results?.view == .results)
    }

    @Test("searching instead for the original query does not record it")
    func searchInstead() async {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])

        await model.searchInstead(for: "dafft")

        #expect(model.committed == "dafft")
        #expect(await !rig.search.log.calls.contains(.record("dafft")))
    }

    @Test("clearing empties the box and the results")
    func clearing() async {
        let model = rig.searchModel()
        await answer(with: [Fixture.track("t1")])
        await model.submit("daft")

        model.clear()

        #expect(model.text == "")
        #expect(model.committed == "")
        #expect(model.results == nil)
    }

    @Test("a newer search replaces one that is still waiting for its answer")
    func newerSearchWins() async throws {
        let model = rig.searchModel()
        let gate = Gate()
        await rig.search.onSearch { request in
            if request.query == "first" { await gate.pass() }
            return Fixture.page([Fixture.track(request.query)], query: request.query)
        }

        let first = Task { await model.submit("first") }
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })
        await ended { await model.submit("second") }
        await gate.open()
        await first.finished()

        #expect(model.committed == "second")
        #expect(model.results?.hits == [Fixture.track("second")])
    }

    @Test("the recent searches load when the screen appears")
    func recentSearchesLoad() async {
        let model = rig.searchModel()
        let entries = [
            HistoryEntry(query: "daft punk"),
            HistoryEntry(query: "justice"),
        ]
        await rig.search.onHistory { entries }

        await model.appear()

        #expect(model.recent.entries == .loaded(entries))
    }

    @Test("no recent searches yet is an empty list, not an error")
    func recentSearchesEmpty() async {
        let model = rig.searchModel()

        await model.appear()

        #expect(model.recent.entries == .loaded([]))
    }

    @Test("recent searches that cannot be loaded say so and load again on request")
    func recentSearchesFail() async {
        let model = rig.searchModel()
        await rig.search.onHistory { .failure(.refused(.server)) }
        await model.appear()
        #expect(model.recent.entries == .failed(.refused(.server)))

        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }
        await model.recent.reload()

        #expect(
            model.recent.entries == .loaded([HistoryEntry(query: "daft punk")]))
    }

    @Test("clearing the history empties the list at once and asks the server")
    func clearHistory() async {
        let model = rig.searchModel()
        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }
        await model.appear()
        await rig.search.onHistory { [] }

        await model.recent.clear()

        #expect(await rig.search.log.calls.contains(.clearHistory))
        #expect(model.recent.entries == .loaded([]))
        #expect(model.recent.clearFailure == nil)
    }

    @Test("a history the server would not clear comes back, with the reason")
    func clearHistoryFails() async {
        let model = rig.searchModel()
        let entry = HistoryEntry(query: "daft punk")
        await rig.search.onHistory { [entry] }
        await model.appear()
        await rig.search.onClear { .failure(.timedOut) }

        await model.recent.clear()

        #expect(model.recent.entries == .loaded([entry]))
        #expect(
            model.recent.clearFailure
                == "Couldn't clear history. The server took too long to answer. Try again.")
        #expect(!model.recent.isClearing)
    }

    @Test("a second clear while the first is running sends nothing")
    func clearHistoryOnce() async throws {
        let model = rig.searchModel()
        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }
        await model.appear()
        let gate = Gate()
        await rig.search.onClear { await gate.pass() }

        let first = Task { await model.recent.clear() }
        try await rig.search.log.waitForCalls(1, matching: { $0 == .clearHistory })
        await ended { await model.recent.clear() }
        await gate.open()
        await first.finished()

        #expect(await rig.search.log.calls.filter { $0 == .clearHistory }.count == 1)
    }

    @Test("favourites are loaded when the screen appears")
    func favouritesLoad() async throws {
        let model = rig.searchModel()
        let hit = Fixture.track("t1")
        await rig.favorites.holding([
            FavoriteEntry(
                key: try #require(hit.favoriteKey),
                ref: FavoriteRef(
                    kind: .track, title: hit.title, subtitle: nil,
                    imageURL: nil))
        ])

        await model.appear()

        #expect(model.rows.isFavorite(hit))
    }
}
