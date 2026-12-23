import AltuneSearch
import AltuneShared
import Testing

@Suite(
    "A row shows saving while its save or its read runs, and says when its read failed",
    .timeLimit(.minutes(1)))
struct SaveGuardTests {
    @Test("a row is saving while its save runs, or after it until a read shows it saved")
    func saveGuard() {
        let plain = Fixture.track("t1")
        let owned = Fixture.track("t1", owned: Fixture.owned(.pending))

        #expect(SaveGuard.isSaving(plain, isBusy: true, isUnread: false))
        #expect(SaveGuard.isSaving(plain, isBusy: false, isUnread: true))
        #expect(!SaveGuard.isSaving(owned, isBusy: false, isUnread: true))
        #expect(!SaveGuard.isSaving(plain, isBusy: false, isUnread: false))
        #expect(SaveGuard.isSaving(plain, busy: [plain.saveKey], unread: []))
        #expect(SaveGuard.isSaving(plain, busy: [], unread: [plain.saveKey]))
        #expect(!SaveGuard.isSaving(plain, busy: [Fixture.track("t2").saveKey], unread: []))
        #expect(SaveGuard.canSave(plain, isSaving: false))
        #expect(!SaveGuard.canSave(plain, isSaving: true))
    }

    @Test(
        "a saved row is saving while its key's save runs, and not while its key only waits for a read"
    )
    func saveGuardSets() {
        let owned = Fixture.track("t1", owned: Fixture.owned(.pending))

        #expect(owned.saveState != .add)
        #expect(SaveGuard.isSaving(owned, busy: [owned.saveKey], unread: []))
        #expect(!SaveGuard.isSaving(owned, busy: [], unread: [owned.saveKey]))
    }

    @Test("an added row is guarded only while a list shows it")
    func guardsAdded() {
        #expect(SaveGuard.guardsAdded(true, showsList: true))
        #expect(!SaveGuard.guardsAdded(true, showsList: false))
        #expect(!SaveGuard.guardsAdded(false, showsList: true))
    }

    @Test(
        "save all guards its added rows only where a list shows them, and a retry shows no busy row"
    )
    func saveAllGuardsAndRetryBusy() {
        let hits = [Fixture.track("t1"), Fixture.track("t2")]
        #expect(SaveGuard.guarded(hits, showsList: true) == ["identity-t1", "identity-t2"])
        #expect(SaveGuard.guarded(hits, showsList: false).isEmpty)
        #expect(SaveGuard.showsBusy(Fixture.track("t1")))
        let failed = Fixture.track("t2", owned: Fixture.owned(.failed))
        #expect(!SaveGuard.showsBusy(failed))
    }

    @Test("a row being saved shows saving, else its own state")
    func state() {
        let track = Fixture.track("t1")

        #expect(SaveGuard.state(of: track, isSaving: true) == .saving)
        #expect(SaveGuard.state(of: track, isSaving: false) == .add)
    }

    @Test("a failed read shows on a row that is still unread and has no message")
    func shown() {
        #expect(
            SaveGuard.readFailureText(.offline, isRowUnread: true, hasMessage: false)
                == "Saved. Couldn't show it yet. You seem to be offline. Pull down to refresh.")
    }

    @Test("a read row, a row with a message, a cancelled or no failure show nothing")
    func notShown() {
        #expect(SaveGuard.readFailureText(.offline, isRowUnread: false, hasMessage: false) == nil)
        #expect(SaveGuard.readFailureText(.offline, isRowUnread: true, hasMessage: true) == nil)
        #expect(SaveGuard.readFailureText(.cancelled, isRowUnread: true, hasMessage: false) == nil)
        #expect(SaveGuard.readFailureText(nil, isRowUnread: true, hasMessage: false) == nil)
    }
}
