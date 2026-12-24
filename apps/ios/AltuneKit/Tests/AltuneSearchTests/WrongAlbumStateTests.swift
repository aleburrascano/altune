import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite(
    "A wrong album report is offered for a track with an album and thanks once sent",
    .timeLimit(.minutes(1)))
struct WrongAlbumStateTests {
    @Test("only an idle report can be sent, and a sent one says thanks")
    func states() {
        #expect(WrongAlbumState.idle.canReport)
        #expect(!WrongAlbumState.sending.canReport)
        #expect(WrongAlbumState.sending.isSending)
        #expect(WrongAlbumState.idle.actionText == Strings.Search.WrongAlbum.action)
        #expect(WrongAlbumState.reported.actionText == Strings.Search.WrongAlbum.Thanks.status)
    }

    @Test("a report is offered for a hit with an album, not one without")
    func offered() {
        #expect(Fixture.track("t1").offersWrongAlbumReport)
        #expect(!Fixture.artist("r1").offersWrongAlbumReport)
    }

    @Test(
        "a wrong-album report is reported once sent, says why it failed, and is idle when it was left"
    )
    func wrongAlbumAfter() {
        #expect(WrongAlbumState.after(nil) == .reported)
        #expect(WrongAlbumState.after(.cancelled) == .idle)
        #expect(
            WrongAlbumState.after(.offline)
                == .failed("Couldn't send that. You seem to be offline. Try again."))
    }
}
