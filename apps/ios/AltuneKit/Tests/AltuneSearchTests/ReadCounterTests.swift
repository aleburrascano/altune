import AltuneSearch
import AltuneTestSupport
import Testing

@MainActor
@Suite("A read is stamped when it is asked, and writes mark their keys", .timeLimit(.minutes(1)))
struct ReadCounterTests {
    @Test("a write of several keys marks every key as being written, not only the first")
    func beginMarksEveryKey() async {
        let counter = ReadCounter()
        var order = WriteOrder<String>()

        _ = counter.begin(["a", "b", "c"], in: &order)
        let read = await counter.read { $0 }

        #expect(order.answered(by: read, among: ["a", "b", "c", "d"]) == ["d"])
    }

    @Test("the oldest open read is the earliest asked that has not settled, and none once all have")
    func oldestOpenRead() async {
        let counter = ReadCounter()
        let gate = Gate()
        let firstRead = started {
            await counter.read { asked in
                await gate.pass()
                return asked
            }
        }

        let (second, whileBothOpen, afterTheFirst) = await counter.read { second in
            let whileBothOpen = counter.oldestOpenRead
            await gate.open()
            await firstRead.finished()
            return (second, whileBothOpen, counter.oldestOpenRead)
        }
        let first = await firstRead.finished()

        #expect(whileBothOpen == first)
        #expect(afterTheFirst == second)
        #expect(counter.oldestOpenRead == nil)
    }

    @Test("a read is open while it runs, and settled once it ends")
    func readSettles() async {
        let counter = ReadCounter()

        let openWhileReading = await counter.read { asked in counter.oldestOpenRead == asked }

        #expect(openWhileReading)
        #expect(counter.oldestOpenRead == nil)
    }

    @Test("an order whose writes all landed with no read open holds nothing")
    func landingWithNoReadOpenKeepsNothing() {
        let counter = ReadCounter()
        var order = WriteOrder<String>()
        _ = counter.begin(["a", "b"], in: &order)

        counter.land(["a", "b"], in: &order)

        #expect(order == WriteOrder())
    }
}
