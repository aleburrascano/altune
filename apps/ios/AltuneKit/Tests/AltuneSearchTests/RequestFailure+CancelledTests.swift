import AltuneSearch
import AltuneShared
import Testing

@Suite("A cancelled request is quiet, and every other one is reported", .timeLimit(.minutes(1)))
struct RequestFailureCancelledTests {
    @Test("only a cancelled request is cancelled, and every other failure is reported")
    func onlyCancelledIsQuiet() {
        #expect(RequestFailure.cancelled.isCancelled)
        #expect(!RequestFailure.offline.isCancelled)
        #expect(RequestFailure.offline.isReported)
        #expect(!RequestFailure.cancelled.isReported)
    }
}
