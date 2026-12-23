import AltuneSearch
import AltuneTestSupport
import Testing

@MainActor
@Suite("A wait for a task ends with the task", .timeLimit(.minutes(1)))
struct FinishedTests {
    @Test("a wait for a task that is cancelled cancels the task it waits for")
    func cancelledWaitCancelsTheTask() async {
        let gate = Gate()
        let work = Task {
            await gate.pass()
            return Task.isCancelled
        }
        let waiting = Task { await work.finished() }

        waiting.cancel()

        #expect(await ended(waiting) == true)
    }
}
