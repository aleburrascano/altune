import AltuneSearch
import AltuneShared
import Testing

@Suite("A failure is worded with its reason, and a cancelled one says nothing")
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
}
