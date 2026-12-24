import AltuneShared
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct SystemTimersTests {
    @Test("a timer stopped after its sleep ended, but before its turn came, does not run")
    func stoppedAfterItsSleep() async {
        let timers = SystemTimers(sleep: { _ in })
        var ran: [String] = []

        let stop = timers.after(milliseconds: 1) { ran.append("stopped") }
        stop()
        await withCheckedContinuation { done in
            _ = timers.after(milliseconds: 1) {
                ran.append("kept")
                done.resume()
            }
        }

        #expect(ran == ["kept"])
    }
}
