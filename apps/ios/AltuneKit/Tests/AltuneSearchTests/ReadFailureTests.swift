import AltuneSearch
import AltuneShared
import Testing

@Suite(
    "A failed read keeps a shown value and reports, or shows the failure", .timeLimit(.minutes(1)))
struct ReadFailureTests {
    @Test("a failed read is reported over a shown value and shown over none")
    func reportedOrShown() {
        #expect(ReadFailure(.offline, isShowingValue: true) == .reported)
        #expect(ReadFailure(.offline, isShowingValue: false) == .shown)
    }

    @Test("a cancelled read is neither reported nor shown")
    func cancelled() {
        #expect(ReadFailure(.cancelled, isShowingValue: true) == .cancelled)
        #expect(ReadFailure(.cancelled, isShowingValue: false) == .cancelled)
    }

    @Test("a pull refreshes only a shown value, and with nothing shown it loads")
    func pullWithNothingShownLoads() {
        #expect(Load<Int>.loaded(1).refreshable == 1)
        #expect(Load<Int>.loading.refreshable == nil)
        #expect(Load<Int>.failed(.offline).refreshable == nil)
    }
}
