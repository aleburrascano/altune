import AltuneSearch
import Testing

@Suite("A retry that did not start says why", .timeLimit(.minutes(1)))
struct RetryOutcomeTests {
    @Test(
        "a started retry says nothing, and one that did not start says why and what to do",
        arguments: [
            (RetryOutcome.started, String?.none),
            (.notFailed, "This song is no longer marked as failed, so there is nothing to retry."),
            (.gone, "This song is no longer in your library. Save it again to get it back."),
        ])
    func message(outcome: RetryOutcome, text: String?) {
        #expect(outcome.message == text)
    }
}
