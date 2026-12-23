import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "A result says what it is in the library and what can be done with it", .timeLimit(.minutes(1)))
struct HitTests {
    @Test(
        "a hit's save state follows the status the server sent",
        arguments: [
            (nil as OwnedStatus?, SaveState.add),
            (.pending, .saving),
            (.ready, .ready),
            (.failed, .failed),
            (.unknown, .unknown),
        ]
    )
    func saveState(status: OwnedStatus?, state: SaveState) {
        let hit = Fixture.track("t1", owned: status.map { Fixture.owned($0) })

        #expect(hit.saveState == state)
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

    @Test("a retried download's failure says the retry failed")
    func retryFailed() {
        let failed = Fixture.track("t1", owned: Fixture.owned(.failed))

        #expect(
            failed.saveFailure(.offline) == "Couldn't retry. You seem to be offline. Try again.")
        #expect(
            Fixture.track("t2").saveFailure(.offline)
                == "Couldn't save. You seem to be offline. Try again.")
        #expect(failed.saveFailure(.cancelled) == nil)
    }
}
