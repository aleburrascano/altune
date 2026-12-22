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

    @Test("a read that runs and lands while a write is still running does not answer for its key")
    func readLandingDuringWrite() async throws {
        let readClock = ReadClock()
        let queue = ReadQueue(readClock: readClock)
        let marks = WriteMarks<String>(readClock: readClock)
        let steps = CallLog<Int>()
        let sent = Gate()
        let seen = WriteSeen()

        let writing = Task {
            await marks.write("k") { _ in
                await steps.record(1)
                await sent.pass()
            }
        }
        try await steps.waitForCalls(1)
        await queue.run { asked in
            seen.keys = marks.answered(by: asked, among: ["k"])
            return ReadEnded.read
        }
        let during = seen.keys
        await sent.open()
        await ended(writing)
        await queue.run { asked in
            seen.keys = marks.answered(by: asked, among: ["k"])
            return ReadEnded.read
        }

        #expect(during == [])
        #expect(seen.keys == ["k"])
    }

    @Test("a read that lands while a write of several keys runs answers for none of them")
    func readLandingDuringWriteOfSeveral() async throws {
        let readClock = ReadClock()
        let queue = ReadQueue(readClock: readClock)
        let marks = WriteMarks<String>(readClock: readClock)
        let steps = CallLog<Int>()
        let sent = Gate()
        let seen = WriteSeen()

        let writing = Task {
            await marks.writeAll(["a", "b", "c"]) { _ in
                await steps.record(1)
                await sent.pass()
            }
        }
        try await steps.waitForCalls(1)
        await queue.run { asked in
            seen.keys = marks.answered(by: asked, among: ["a", "b", "c", "d"])
            return ReadEnded.read
        }
        await sent.open()
        await ended(writing)

        #expect(seen.keys == ["d"])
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

    @Test("a landing is kept while a read asked before it is open, and dropped once none is")
    func landingKeptWhileOlderReadOpen() async throws {
        let readClock = ReadClock()
        let queue = ReadQueue(readClock: readClock)
        let marks = WriteMarks<String>(readClock: readClock)
        let steps = CallLog<Int>()
        let held = Gate()
        let seen = WriteSeen()

        let reading = Task {
            await queue.run { asked in
                await steps.record(1)
                await held.pass()
                seen.keys = marks.answered(by: asked, among: ["k"])
                return ReadEnded.read
            }
        }
        try await steps.waitForCalls(1)
        await marks.write("k") { _ in }
        let keptWhileOpen = marks.landings
        await held.open()
        await ended(reading)
        await marks.write("other") { _ in }

        #expect(keptWhileOpen == 1)
        #expect(seen.keys == [])
        #expect(marks.landings == 0)
    }

    @Test("writes that land with no read open keep no landing, however many land")
    func landingsStayBounded() async {
        let marks = WriteMarks<Int>(readClock: ReadClock())

        for key in 0..<500 { await marks.write(key) { _ in } }

        #expect(marks.landings == 0)
    }
}
