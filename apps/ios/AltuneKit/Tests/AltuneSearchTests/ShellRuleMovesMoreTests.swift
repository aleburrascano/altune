import AltuneSearch
import AltuneShared
import AltuneStrings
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

    @Test(
        "a heart add shows on first, then on unless full, off on failure; a remove shows off first only when asked"
    )
    func heartWrites() {
        #expect(HeartWrite.add.shownFirst == true)
        #expect(HeartWrite.add.shown(after: .added))
        #expect(!HeartWrite.add.shown(after: .full))
        #expect(HeartWrite.add.shownOnFailure == false)
        #expect(HeartWrite.remove(showsFirst: true).shownFirst == false)
        #expect(HeartWrite.remove(showsFirst: true).shownOnFailure == true)
        #expect(HeartWrite.remove(showsFirst: false).shownFirst == nil)
        #expect(HeartWrite.remove(showsFirst: false).shownOnFailure == nil)
        #expect(!HeartWrite.remove(showsFirst: false).shown(after: nil))
        #expect(
            FavoriteShown.keys([FavoriteKey("a")], showing: FavoriteKey("b"), isOn: nil) == [
                FavoriteKey("a")
            ])
        #expect(FavoriteShown.keys(nil, showing: FavoriteKey("b"), isOn: nil) == nil)
    }

    @Test("clear shows an empty list first and puts the old one back when it fails")
    func historyClearing() {
        let entry = HistoryEntry(query: "daft")
        let clearing = HistoryClearing(before: [entry])
        #expect(clearing.shownFirst == .loaded([]))
        #expect(clearing.shownOnFailure == .loaded([entry]))
    }

    @Test(
        "a wrong-album report goes to reported when sent and back to idle with a message when it fails"
    )
    func wrongAlbumAfter() {
        #expect(WrongAlbumState.after(nil) == .reported)
        #expect(WrongAlbumState.after(.offline) == .idle)
        #expect(WrongAlbumState.message(nil) == nil)
        #expect(WrongAlbumState.message(.cancelled) == nil)
        #expect(
            WrongAlbumState.message(.offline)
                == Strings.Search.WrongAlbum.failed(reason: RequestFailure.offline.reason))
        #expect(ResolutionPhase.loading.after(Hit?.none) == .missing)
    }
}
