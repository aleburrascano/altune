import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite(
    "The search screen loads recent searches and favourites as it appears",
    .timeLimit(.minutes(1)))
struct SearchAppearTests: SearchModelSuite {
    let rig = Rig()

    @Test("the recent searches load when the screen appears")
    func recentSearchesLoad() async {
        let model = rig.searchModel()
        let entries = [
            HistoryEntry(query: "daft punk"),
            HistoryEntry(query: "justice"),
        ]
        await rig.search.onHistory { entries }

        await model.appear()

        #expect(model.recent.list == .entries(entries))
    }

    @Test("no recent searches yet is an empty list, not an error")
    func recentSearchesEmpty() async {
        let model = rig.searchModel()

        await model.appear()

        #expect(model.recent.list == .start)
    }

    @Test("recent searches that cannot be loaded say so and load again on request")
    func recentSearchesFail() async throws {
        let model = rig.searchModel()
        await rig.search.onHistory { .failure(.refused(.server)) }
        await model.appear()
        try #require(
            model.recent.list
                == .failed("Couldn't load recent searches. The server had a problem. Try again."))

        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }
        await model.recent.reload()

        #expect(
            model.recent.list == .entries([HistoryEntry(query: "daft punk")]))
    }

    @Test("a history the server would not clear comes back, with the reason")
    func clearHistoryFails() async {
        let model = rig.searchModel()
        let entry = HistoryEntry(query: "daft punk")
        await rig.search.onHistory { [entry] }
        await model.appear()
        await rig.search.onClear { .failure(.timedOut) }

        await model.recent.clear()

        #expect(model.recent.list == .entries([entry]))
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
                key: "daft punk|song t1",
                ref: FavoriteRef(
                    kind: .track, title: hit.title, subtitle: nil,
                    imageURL: nil))
        ])

        await model.appear()

        #expect(model.rows.row(for: hit, at: 0).favorite.isOn)
    }
}
