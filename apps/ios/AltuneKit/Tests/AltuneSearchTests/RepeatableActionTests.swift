import AltuneSearch
import Testing

@Suite("An action run again keeps its last failure shown", .timeLimit(.minutes(1)))
struct RepeatableActionTests {
    @Test("a failed action started again is busy and still says why it failed")
    func startedAgain() {
        let again = RepeatableAction.failed("Offline.").started

        #expect(again.isRunning)
        #expect(again.failure == "Offline.")
    }

    @Test("a failure that arrives while the action runs is shown before the action ends")
    func failsWhileRunning() {
        let running = RepeatableAction.idle.started.showing("Offline.")

        #expect(running.isRunning)
        #expect(running.failure == "Offline.")
        #expect(running.ended == .failed("Offline."))
    }

    @Test("an action whose failure was taken away ends idle")
    func endsIdle() {
        #expect(RepeatableAction.failed("Offline.").started.showing(nil).ended == .idle)
    }
}
