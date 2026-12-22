import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite("A wrong album report is offered for a track with an album and thanks once sent")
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
        #expect(WrongAlbumReport.isOffered(for: Fixture.track("t1")))
        #expect(!WrongAlbumReport.isOffered(for: Fixture.artist("r1")))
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
