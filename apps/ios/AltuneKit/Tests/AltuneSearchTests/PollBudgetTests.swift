import AltuneSearch
import Testing

@Suite(
    "A download is looked at again only while it is wanted and has budget", .timeLimit(.minutes(1)))
struct PollBudgetTests {
    @Test("a download look starts once, and goes on while it is wanted and has budget")
    func acquisitionLooks() {
        #expect(PollBudget.starts(isPolling: false, isWanted: true))
        #expect(!PollBudget.starts(isPolling: true, isWanted: true))
        #expect(!PollBudget.starts(isPolling: false, isWanted: false))
        #expect(PollBudget.acquisition.continues(isCancelled: false, isWanted: true, looks: 0))
        #expect(!PollBudget.acquisition.continues(isCancelled: true, isWanted: true, looks: 0))
        #expect(!PollBudget.acquisition.continues(isCancelled: false, isWanted: false, looks: 0))
        #expect(
            PollBudget.acquisition.continues(
                isCancelled: false, isWanted: true, looks: 35))
        #expect(
            !PollBudget.acquisition.continues(
                isCancelled: false, isWanted: true, looks: 36))
    }
}
