import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("Suggestions follow the typed text after a short pause", .timeLimit(.minutes(1)))
struct SearchSuggestionTests: SearchModelSuite {
    let rig = Rig()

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
        try #require(model.suggestions == found)
        try #require(await rig.search.log.calls.contains(.suggest("daf")))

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

    @Test("suggestions for older text that land after a submit are not shown for newer text")
    func lateSuggestionsAreDropped() async throws {
        let model = rig.searchModel()
        await answer(with: [])
        let gate = Gate()
        await rig.search.onSuggest { query in
            await gate.pass()
            return [Suggestion(text: "\(query) punk", kind: .artist)]
        }

        model.edit("daf")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.12)
        try await rig.search.log.waitForCalls(1, matching: { $0.isSuggest })
        await model.submit("daft")
        await ended { await model.suggestionsSettled() }
        model.edit("daft p")

        #expect(model.suggestions == [])
        await gate.open()
    }

    @Test("submitting stops a suggestion request that still waits for its pause")
    func submitStopsWaitingSuggestions() async throws {
        let model = rig.searchModel()
        await answer(with: [])

        model.edit("daf")
        try await rig.clock.waitForSleepers(2)
        await model.submit("daft")
        rig.clock.advance(by: 0.12)
        await ended { await model.suggestionsSettled() }
        model.edit("daft p")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.12)
        await ended { await model.suggestionsSettled() }

        #expect(await rig.search.log.calls.filter(\.isSuggest) == [.suggest("daft p")])
    }

    @Test("a suggestion pause that a submit stops just as it ends sends no request")
    func suggestionPauseStoppedAsItEnds() async throws {
        let clock = HeldWakeClock(manual: rig.clock)
        let feature = SearchFeature(
            servers: SearchServers(
                catalog: CatalogServers(search: rig.search, detail: rig.detail),
                collection: CollectionServers(favorites: rig.favorites, library: rig.library)),
            device: SearchDevice(playback: rig.playback, clock: clock),
            reporting: SearchReporting(signals: .silent, makeEventID: { Rig.eventID }))
        let model = feature.makeSearchModel()
        await answer(with: [])

        model.edit("daf")
        try await rig.clock.waitForSleepers(2)
        rig.clock.advance(by: 0.12)
        try await clock.woke.waitForCalls(1)
        await model.submit("daft")
        await clock.wakes.open()
        await ended { await model.suggestionsSettled() }

        #expect(await clock.woke.calls == [Rig.start.addingTimeInterval(0.12)])
        #expect(await rig.search.log.calls.filter(\.isSuggest) == [])
    }
}
