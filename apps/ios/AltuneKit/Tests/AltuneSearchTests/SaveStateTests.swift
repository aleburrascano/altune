import AltuneSearch
import Foundation
import Testing

@Suite(
    "A result says where it stands in the library and what can be done with it",
    .timeLimit(.minutes(1)))
struct SaveStateTests {
    @Test(
        "a hit's save state follows the status the server sent",
        arguments: [
            (nil as OwnedStatus?, SaveState.add, "Save", true),
            (.pending, .saving, "Saving…", false),
            (.ready, .ready, "Saved", false),
            (.failed, .failed, "Retry", true),
            (.unknown, .unknown, "In library", false),
        ]
    )
    func saveState(status: OwnedStatus?, state: SaveState, text: String, actionable: Bool) {
        let hit = Fixture.track("t1", owned: status.map { Fixture.owned($0) })

        #expect(hit.saveState == state)
        #expect(state.text == text)
        #expect(state.isActionable == actionable)
    }

    @Test(
        "each save state explains where the track stands",
        arguments: [
            (SaveState.add, "Not in your library yet. Save it to download it."),
            (.saving, "Downloading to your library…"),
            (.ready, "In your library."),
            (.unknown, "In your library."),
            (.failed, "The download failed. Press Retry to try again."),
        ]
    )
    func saveStateExplanation(state: SaveState, text: String) {
        #expect(state.explanation == text)
    }

    @Test("only a ready track with an owned id can be played from the library")
    func playable() {
        #expect(Fixture.track("t1", owned: Fixture.owned(.ready)).playableTrack?.trackID == "u1")
        #expect(Fixture.track("t1", owned: Fixture.owned(.pending)).playableTrack == nil)
        #expect(Fixture.track("t1").playableTrack == nil)
    }

    @Test("a track can be played when owned or when it has a preview")
    func canPlay() {
        #expect(Fixture.track("t1", owned: Fixture.owned(.ready)).canPlay)
        #expect(Fixture.track("t1", preview: true).canPlay)
        #expect(!Fixture.track("t1").canPlay)
        #expect(!Fixture.album("a1").canPlay)
        let preview = URL(string: "https://p.test/a.mp3")
        #expect(
            !Hit(kind: .album, title: "a") { $0.previewURL = preview }.canPlay)
    }

    @Test(
        "an album or artist shows the server's owned count, with the track count when known",
        arguments: [
            (
                Fixture.album("a1", ownedCount: 3, trackCount: 12),
                "3 of 12 in your library" as String?
            ),
            (Fixture.album("a1", ownedCount: 3), "3 in your library"),
            (Fixture.album("a1", ownedCount: 0, trackCount: 12), nil),
            (Fixture.album("a1"), nil),
            (Fixture.artist("r1", ownedCount: 1), "1 in your library"),
            (Fixture.track("t1"), nil),
        ]
    )
    func libraryCount(hit: Hit, text: String?) {
        #expect(hit.libraryCountText == text)
    }

    @Test("a hit with no owned count gets no library note, whatever its name")
    func ownershipNeverFromNames() {
        let same = Hit(kind: .album, title: "Discovery") { $0.subtitle = "Daft Punk" }

        #expect(same.libraryCountText == nil)
        #expect(same.saveState == .add)
    }

    @Test("only a failed track in the library is a retry")
    func isRetry() {
        #expect(Fixture.track("t1", owned: Fixture.owned(.failed)).isRetry)
        #expect(!Fixture.track("t1").isRetry)
        #expect(!Fixture.track("t1", owned: Fixture.owned(.pending)).isRetry)
    }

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
}
