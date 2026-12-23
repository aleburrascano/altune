import AltuneSearch
import Testing

@MainActor
@Suite("A read is stamped when it is asked, and writes mark their keys", .timeLimit(.minutes(1)))
struct StampsTests {
    @Test("a write of several keys marks every key as being written, not only the first")
    func beginMarksEveryKey() {
        let counter = SharedReadCounter()
        var order = WriteOrder<String>()

        _ = counter.begin(["a", "b", "c"], in: &order)
        let read = counter.next()

        #expect(order.answered(by: read, among: ["a", "b", "c", "d"]) == ["d"])
    }

    @Test("the oldest open read is the earliest asked that has not settled, and none once all have")
    func oldestOpenRead() {
        var counter = ReadCounter()
        let first = counter.ask()
        let second = counter.ask()
        _ = counter.next()

        let whileBothOpen = counter.oldestOpenRead
        counter.settle(first)
        let afterTheFirst = counter.oldestOpenRead
        counter.settle(second)

        #expect(whileBothOpen == first)
        #expect(afterTheFirst == second)
        #expect(counter.oldestOpenRead == nil)
    }
}
