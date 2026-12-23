import AltuneSearch
import AltuneTestSupport
import Testing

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
        var turns = 0
        while !work.isCancelled, turns < 10_000 {
            turns += 1
            await Task.yield()
        }
        let cancelled = work.isCancelled
        await gate.open()
        let sawCancel = await waiting.value

        #expect(cancelled)
        #expect(sawCancel)
    }
}
