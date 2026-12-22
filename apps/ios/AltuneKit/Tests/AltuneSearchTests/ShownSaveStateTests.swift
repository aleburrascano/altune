import AltuneSearch
import AltuneShared
import Testing

@Suite("A row being saved shows saving over its own state", .timeLimit(.minutes(1)))
struct ShownSaveStateTests {
    @Test("a row being saved shows saving, else its own state")
    func state() {
        let track = Fixture.track("t1")

        #expect(SaveGuard.state(of: track, isSaving: true) == .saving)
        #expect(SaveGuard.state(of: track, isSaving: false) == track.saveState)
    }

    @Test("an unreleased row shows its failure, and saving while it is saved")
    func unreleasedRow() {
        let plain = UnreleasedRowValue(UnreleasedHit(identityKey: IdentityKey("u"), title: "Leak"))

        let failed = plain.shown(failure: "Couldn't save.", isSaving: false)
        let saving = plain.shown(failure: nil, isSaving: true)

        #expect(failed.error == "Couldn't save.")
        #expect(failed.card == plain.card)
        #expect(saving.card == .saving)
        #expect(saving.error == nil)
    }

    @Test("only text that is not empty counts as a typed search")
    func typedSearch() {
        #expect(SearchQuery.countsAsTyped("daft"))
        #expect(!SearchQuery.countsAsTyped(""))
    }
}
