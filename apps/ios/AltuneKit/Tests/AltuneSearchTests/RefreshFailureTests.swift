import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite(
    "A refresh shows its real failure, and a cancelled one leaves the message as it was",
    .timeLimit(.minutes(1)))
struct RefreshFailureTests {
    @Test("a real failure is chosen over a cancelled one")
    func realOverCancelled() {
        #expect(FailureMessage.chosen([.cancelled, nil, .offline]) == .offline)
        #expect(FailureMessage.chosen([nil, .cancelled]) == .cancelled)
        #expect(FailureMessage.chosen([nil, nil]) == nil)
    }

    @Test("a cancelled refresh keeps the shown message, a done one clears it")
    func cancelledKeeps() {
        let shown = "Couldn't refresh."

        #expect(FailureMessage.refresh(after: .cancelled, shown: shown) == shown)
        #expect(FailureMessage.refresh(after: nil, shown: shown) == nil)
        #expect(
            FailureMessage.refresh(after: .offline, shown: nil)
                == Strings.Search.Refresh.failed(reason: RequestFailure.offline.reason))
    }
}
