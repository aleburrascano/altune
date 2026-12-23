import AltuneSearch
import AltuneShared
import Testing

@Suite("A top match is the first hit, or says why there is none", .timeLimit(.minutes(1)))
struct TopMatchOutcomeTests {
    @Test("the first hit is the match, and an empty page is no match for the name")
    func fromPage() {
        let artist = Fixture.artist("r1")
        let found = TopMatchOutcome(page: Fixture.page([artist]), name: "daft")
        let none = TopMatchOutcome(page: Fixture.page([]), name: "daft")

        #expect(
            found.match
                == DetailTarget(
                    kind: .artist, source: Fixture.source("r1"), query: "Artist r1",
                    searchID: "search-1"))
        #expect(found.missing == nil)
        #expect(none.match == nil)
        #expect(none.missing == "Nothing found for daft.")
        #expect(TopMatchOutcome.notSearchable("d").missing == "Nothing found for d.")
    }

    @Test("a failure names the person and the reason, and a cancelled one is only cancelled")
    func fromFailure() {
        let failed = TopMatchOutcome(failure: .offline, name: "daft")

        #expect(failed.failure == "Couldn't search for daft. You seem to be offline. Try again.")
        #expect(failed.missing == nil)
        #expect(TopMatchOutcome(failure: .cancelled, name: "daft") == .cancelled)
    }

    @Test("a top match found after its task was cancelled is cancelled")
    func topMatchCancelled() {
        let page = Fixture.page([Fixture.artist("r1")])

        #expect(TopMatchOutcome(page: page, name: "r1", isCancelled: true) == .cancelled)
        #expect(TopMatchOutcome(page: page, name: "r1") != .cancelled)
    }
}
