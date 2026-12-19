import AltuneSearch
import AltuneShared
import Testing

@Suite("The rules the search Shell asks of Core")
struct ShellRuleMovesMoreTests {
    @Test("a read clears a save message only when a failed read put it there")
    func readClearsReadFailure() {
        let key = Fixture.track("t1").saveKey
        var errors = RowErrors()
        errors.set(.save(key), "save failed")
        errors.clearReadFailure(key)
        #expect(errors.message(for: .save(key)) == "save failed")
        errors.setReadFailure(key, "read failed")
        errors.clearReadFailure(key)
        #expect(errors.message(for: .save(key)) == nil)
        errors.setReadFailure(key, nil)
        #expect(errors.message(for: .save(key)) == nil)
        errors.setReadFailure(key, "read failed")
        errors.set(.save(key), "save failed")
        errors.clearReadFailure(key)
        #expect(errors.message(for: .save(key)) == "save failed")
    }

    @Test(
        "save all guards its added rows only where a list shows them, and a retry shows no busy row"
    )
    func saveAllGuardsAndRetryBusy() {
        let hits = [Fixture.track("t1"), Fixture.track("t2")]
        #expect(SaveGuard.guarded(hits, showsList: true) == hits.map(\.saveKey))
        #expect(SaveGuard.guarded(hits, showsList: false).isEmpty)
        #expect(SaveGuard.showsBusy(Fixture.track("t1")))
        let failed = Fixture.track("t2", owned: Fixture.owned(.failed))
        #expect(SaveGuard.showsBusy(failed) == !failed.isRetry)
    }

    @Test("results are reported shown only with rows, and the pane follows the suggestions")
    func shownAndPaneFromLists() {
        let first = Fixture.page([Fixture.track("t1")], searchID: "s1")
        #expect(
            ShownReport.due(on: first, hits: [Fixture.track("t1")], reported: nil)
                == ShownReport.due(on: first, hasHits: true, reported: nil))
        #expect(ShownReport.due(on: first, hits: [], reported: nil) == nil)
        #expect(
            DiscoverPane(suggestions: [Suggestion(text: "daft", kind: .artist)], hasResults: true)
                == .suggestions)
        #expect(DiscoverPane(suggestions: [], hasResults: true) == .results)
    }

    @Test(
        "clear starts only when not clearing and a list is shown, and a pull with nothing shown loads"
    )
    func clearStartAndPull() {
        let entry = HistoryEntry(query: "daft")
        #expect(Load.loaded([entry]).clearable(isClearing: false) == [entry])
        #expect(Load.loaded([entry]).clearable(isClearing: true) == nil)
        #expect(Load<[HistoryEntry]>.loading.clearable(isClearing: false) == nil)
        #expect(Load<Int>.loaded(1).refreshable == 1)
        #expect(Load<Int>.loading.refreshable == nil)
        #expect(Load<Int>.failed(.offline).refreshable == nil)
    }

    @Test("a heart shown on or off adds or drops its key")
    func heartKeys() {
        let first = FavoriteKey("a")
        let second = FavoriteKey("b")
        #expect(FavoriteShown.keys(nil, showing: first, isOn: true) == [first])
        #expect(FavoriteShown.keys([first, second], showing: first, isOn: false) == [second])
        #expect(FavoriteShown.keys(nil, showing: first, isOn: false) == [])
        #expect(FavoriteShown.isOn(first, in: [first]))
        #expect(!FavoriteShown.isOn(second, in: [first]))
        #expect(!FavoriteShown.isOn(nil, in: [first]))
        #expect(!FavoriteShown.isOn(first, in: nil))
    }
}
