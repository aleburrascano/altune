import AltuneShared
import Testing

@Suite(.timeLimit(.minutes(1)))
struct ActionStateTests {
    @Test(
        "an action is running or failed, never both",
        arguments: [
            (ActionState<String>.idle, false, nil),
            (.running, true, nil),
            (.failed("no"), false, "no"),
        ]
    )
    func readsOneState(state: ActionState<String>, isRunning: Bool, failure: String?) {
        #expect(state.isRunning == isRunning)
        #expect(state.failure == failure)
    }

    @Test("an action that ended is failed with its failure, and idle without one")
    func ends() {
        #expect(ActionState(endedWith: "no") == .failed("no"))
        #expect(ActionState<String>(endedWith: nil) == .idle)
    }
}
