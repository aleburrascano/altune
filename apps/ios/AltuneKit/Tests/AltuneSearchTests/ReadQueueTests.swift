import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Observation
import Testing

@MainActor
@Observable
private final class Steps {
    var taken: [String] = []
}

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
@Suite("A read waiting for its turn leaves the line when cancelled", .timeLimit(.minutes(1)))
struct ReadQueueTests {
    @Test("a cancelled waiter leaves without reading, and the reads after it still run in order")
    func cancelledWaiterLeaves() async throws {
        let queue = ReadQueue(readClock: ReadClock())
        let gate = Gate()
        let steps = Steps()
        let held = Task {
            await queue.run { (_: ReadAsked) -> RequestFailure? in
                steps.taken.append("started")
                await gate.passEvenIfCancelled()
                steps.taken.append("held")
                return nil
            }
        }
        try await eventually { steps.taken == ["started"] }
        let cancelled = Task {
            await queue.run { (_: ReadAsked) -> RequestFailure? in
                steps.taken.append("cancelled")
                return nil
            }
        }
        try await eventually { queue.waiting == 1 }
        let after = Task {
            await queue.run { (_: ReadAsked) -> RequestFailure? in
                steps.taken.append("after")
                return nil
            }
        }
        try await eventually { queue.waiting == 2 }

        cancelled.cancel()
        try await eventually { queue.waiting == 1 }
        await ended(cancelled)
        await gate.open()
        await ended(held)
        await ended(after)

        #expect(steps.taken == ["started", "held", "after"])
    }

    @Test("a cancelled waiter is told its read was cancelled")
    func cancelledWaiterHearsCancelled() async throws {
        let queue = ReadQueue(readClock: ReadClock())
        let gate = Gate()
        let steps = Steps()
        let held = Task {
            await queue.run { (_: ReadAsked) -> RequestFailure? in
                steps.taken.append("started")
                await gate.passEvenIfCancelled()
                return nil
            }
        }
        try await eventually { steps.taken == ["started"] }
        let waiting = Task { () -> RequestFailure? in
            await queue.run { (_: ReadAsked) -> RequestFailure? in nil }
        }
        try await eventually { queue.waiting == 1 }

        waiting.cancel()
        try await eventually { queue.waiting == 0 }
        let answer = await ended(waiting)
        await gate.open()
        await ended(held)

        #expect(answer == .some(.some(.cancelled)))
    }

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

    @Test("a read cancelled before it joins the line leaves at once, while the one ahead runs")
    func cancelledBeforeJoining() async throws {
        let queue = ReadQueue(readClock: ReadClock())
        let gate = Gate()
        let steps = Steps()
        let held = Task {
            await queue.run { (_: ReadAsked) -> RequestFailure? in
                steps.taken.append("started")
                await gate.passEvenIfCancelled()
                return nil
            }
        }
        try await eventually { steps.taken == ["started"] }
        let early = Task { () -> RequestFailure? in
            withUnsafeCurrentTask { $0?.cancel() }
            let answer = await queue.run { (_: ReadAsked) -> RequestFailure? in
                steps.taken.append("early")
                return nil
            }
            steps.taken.append("left")
            return answer
        }

        try await eventually { steps.taken == ["started", "left"] }
        let answer = await ended(early)
        await gate.open()
        await ended(held)

        #expect(answer == .some(.some(.cancelled)))
        #expect(queue.waiting == 0)
    }

    @Test(
        "a state that left the line before its turn goes back to what it was, unless another read changed it"
    )
    func loadMoreAfterSkip() {
        #expect(ReadEnded.skipped.shown(MorePages.loading, before: .idle) == .idle)
        #expect(ReadEnded.skipped.shown(MorePages.loading, before: .failed("x")) == .failed("x"))
        #expect(ReadEnded.read.shown(MorePages.idle, before: .failed("x")) == .idle)
        #expect(ReadEnded.skipped.shown(MorePages.idle, before: .failed("x")) == .idle)
        #expect(ReadEnded.skipped.shown(ResolutionPhase.loading, before: .missing) == .missing)
        #expect(ReadEnded.skipped.shown(Load<Int>.loading, before: .loaded(1)) == .loaded(1))
        #expect(ReadEnded.skipped.shown(Load<Int>.loaded(2), before: .loaded(1)) == .loaded(2))
        #expect(ReadEnded.read.shown(Load<Int>.loading, before: .loaded(1)) == .loading)
    }
}
