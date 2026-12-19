import AltuneSearch
import AltuneTestSupport
import Testing

@MainActor
private final class WriteSeen {
    var keys: [String]?
}

@MainActor
@Suite(
    "A queued read answers for a write only when the write landed before the read's turn",
    .timeLimit(.minutes(1)))
struct WriteMarksTests {
    @Test("a read asked while a write is in flight does not answer for it, though it answers after")
    func readDuringWrite() async throws {
        let readClock = ReadClock()
        let queue = ReadQueue(readClock: readClock)
        let marks = WriteMarks<String>(readClock: readClock)
        let steps = CallLog<Int>()
        let sent = Gate()
        let answered = Gate()
        let seen = WriteSeen()

        let writing = Task {
            await marks.write("k") { _ in
                await steps.record(1)
                await sent.pass()
            }
        }
        try await steps.waitForCalls(1)
        let reading = Task {
            await queue.run { asked in
                await steps.record(2)
                await answered.pass()
                seen.keys = marks.answered(by: asked, among: ["k"])
                return ReadEnded.read
            }
        }
        try await steps.waitForCalls(2)
        await sent.open()
        await ended(writing)
        await answered.open()
        await ended(reading)

        #expect(seen.keys == [])
    }

    @Test("a read that waits in line while a write lands answers for it, as its turn starts after")
    func readWaitingThroughWrite() async throws {
        let readClock = ReadClock()
        let queue = ReadQueue(readClock: readClock)
        let marks = WriteMarks<String>(readClock: readClock)
        let steps = CallLog<Int>()
        let held = Gate()
        let seen = WriteSeen()

        let first = Task {
            await queue.run { _ in
                await steps.record(1)
                await held.pass()
                return ReadEnded.read
            }
        }
        try await steps.waitForCalls(1)
        let second = Task {
            await queue.run { asked in
                seen.keys = marks.answered(by: asked, among: ["k"])
                return ReadEnded.read
            }
        }
        try await eventually { queue.waiting == 1 }
        await marks.write("k") { _ in }
        await held.open()
        await ended(first)
        await ended(second)

        #expect(seen.keys == ["k"])
    }
}
