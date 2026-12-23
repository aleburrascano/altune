import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite(
    "A failure is worded with its reason, and a cancelled one says nothing", .timeLimit(.minutes(1))
)
struct FailureMessageTests {
    @Test("a failure is worded with its reason")
    func worded() {
        let text = FailureMessage.text(.offline) { "Couldn't save. \($0)" }

        #expect(text == "Couldn't save. You seem to be offline.")
    }

    @Test("a cancelled request says nothing")
    func cancelledSaysNothing() {
        #expect(FailureMessage.text(.cancelled) { "Couldn't save. \($0)" } == nil)
    }

    @Test("a failed read shows why, and a cancelled one keeps what was shown")
    func failureShownAfter() {
        let failed = Strings.Search.Unreleased.List.failed(reason:)

        #expect(
            FailureMessage.shown(after: .offline, shown: "before", failed)
                == "Couldn't load unreleased songs. You seem to be offline. Try again.")
        #expect(FailureMessage.shown(after: .cancelled, shown: "before", failed) == "before")
        #expect(FailureMessage.shown(after: .cancelled, shown: nil, failed) == nil)
    }
}
