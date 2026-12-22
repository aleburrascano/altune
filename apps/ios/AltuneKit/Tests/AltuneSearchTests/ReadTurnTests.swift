import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Testing

@MainActor
private final class Turns {
    private var running = 0
    private(set) var mostRunning = 0

    func start() {
        running += 1
        mostRunning = max(mostRunning, running)
    }

    func end() {
        running -= 1
    }
}

@MainActor
@Suite(
    "Reads of one queue run one at a time, in the order they were asked", .timeLimit(.minutes(1)))
struct ReadTurnTests {
    @Test("reads queued behind a held read run one at a time, in the order they were asked")
    func oneReadPerTurn() async throws {
        let queue = ReadQueue(readClock: ReadClock())
        let steps = Steps()
        let names = ["a", "b", "c", "d"]
        let gates = names.map { _ in Gate() }
        let turns = Turns()
        var reads: [Task<RequestFailure?, Never>] = []
        for (name, gate) in zip(names, gates) {
            reads.append(
                Task {
                    await queue.run { (_: ReadAsked) -> RequestFailure? in
                        turns.start()
                        steps.taken.append(name)
                        await gate.passEvenIfCancelled()
                        turns.end()
                        return nil
                    }
                })
            try await eventually { steps.taken.count == 1 }
        }
        try await eventually { queue.waiting == 3 }

        for (index, gate) in gates.enumerated() {
            try await eventually { steps.taken.count > index }
            await gate.open()
        }
        for read in reads { await ended(read) }

        #expect(steps.taken == names)
        #expect(turns.mostRunning == 1)
    }
}
