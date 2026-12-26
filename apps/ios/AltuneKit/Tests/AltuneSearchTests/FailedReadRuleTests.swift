import AltuneSearch
import AltuneShared
import Testing

@Suite("One rule says what a failed or cancelled read leaves on screen", .timeLimit(.minutes(1)))
struct FailedReadRuleTests {
    private let shown = Load<[Int]>.loaded([1])

    @Test("a failure over a shown list keeps the list and is reported")
    func overAList() {
        #expect(shown.after(.offline) == shown)
        #expect(shown.reports(.offline))
    }

    @Test("a failure with nothing shown shows the failure and is not reported")
    func overNothing() {
        #expect(Load<[Int]>.loading.after(.offline) == .failed(.offline))
        #expect(!Load<[Int]>.loading.reports(.offline))
    }

    @Test("a cancelled read leaves the screen as it was, a shown failure included")
    func cancelled() {
        let failed = Load<[Int]>.failed(.refused(.server))

        #expect(failed.after(.cancelled) == failed)
        #expect(Load<[Int]>.loading.after(.cancelled) == .loading)
        #expect(shown.after(.cancelled) == shown)
        #expect(!shown.reports(.cancelled))
    }

    @Test("a detail lookup reports a failure only over a found hit")
    func lookup() {
        let track = Fixture.track("t1")

        #expect(ResolutionPhase.ready(track).reports(.offline))
        #expect(!ResolutionPhase.loading.reports(.offline))
        #expect(!ResolutionPhase.ready(track).reports(.cancelled))
    }

    @Test("a cancelled next page leaves load more idle, a failed one says why")
    func morePages() {
        let saying = { (reason: String) in "Couldn't load more. \(reason) Try again." }
        #expect(MorePages.loading.after(.cancelled, saying: saying) == .idle)
        #expect(
            MorePages.loading.after(.offline, saying: saying)
                == .failed("Couldn't load more. You seem to be offline. Try again."))
    }

    @Test("a read again drops a failed next page once no next page is left, and nothing else")
    func morePagesAfterReread() {
        let failed = MorePages.failed("offline")

        #expect(failed.after(reread: false) == .idle)
        #expect(failed.after(reread: true) == failed)
        #expect(MorePages.loading.after(reread: false) == .loading)
        #expect(MorePages.loading.after(reread: true) == .loading)
        #expect(MorePages.idle.after(reread: false) == .idle)
        #expect(MorePages.idle.after(reread: true) == .idle)
    }
}
