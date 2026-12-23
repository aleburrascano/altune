import AltuneSearch
import Testing

@MainActor
@Suite("A read is stamped when it is asked, and writes mark their keys", .timeLimit(.minutes(1)))
struct StampsTests {
    @Test("a write of several keys marks every key as being written, not only the first")
    func beginMarksEveryKey() {
        let counter = ReadCounter()
        var order = WriteOrder<String>()

        _ = counter.begin(["a", "b", "c"], in: &order)
        let read = counter.next()

        #expect(order.answered(by: read, among: ["a", "b", "c", "d"]) == ["d"])
    }

    @Test("the oldest open read is the earliest asked that has not settled, and none once all have")
    func oldestOpenRead() {
        var tally = ReadTally()
        let first = tally.ask()
        let second = tally.ask()
        _ = tally.next()

        let whileBothOpen = tally.oldestOpenRead
        tally.settle(first)
        let afterTheFirst = tally.oldestOpenRead
        tally.settle(second)

        #expect(whileBothOpen == first)
        #expect(afterTheFirst == second)
        #expect(tally.oldestOpenRead == nil)
    }
}
