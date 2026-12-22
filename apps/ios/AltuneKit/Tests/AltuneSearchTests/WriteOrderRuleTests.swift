import AltuneSearch
import AltuneSearchTesting
import Testing

@MainActor
@Suite("Which reads may undo a write")
struct WriteOrderRuleTests {
    @Test("a read asked before a write lands does not answer for it")
    func earlierReadDoesNotAnswer() async {
        let moments = await Stamps.taken(2)
        var order = WriteOrder<String>()
        order.begin("a")
        #expect(!order.answers(moments[0], for: "a"))
        order.land("a", at: moments[1])
        #expect(!order.answers(moments[0], for: "a"))
        #expect(order.answers(moments[0], for: "b"))
    }

    @Test("a read asked after a write lands answers for it")
    func laterReadAnswers() async {
        let moments = await Stamps.taken(2)
        var order = WriteOrder<String>()
        order.begin("a")
        order.land("a", at: moments[0])
        #expect(order.answers(moments[1], for: "a"))
    }

    @Test("a read asked while a write runs does not answer for it")
    func readDuringWrite() async {
        let moments = await Stamps.taken(2)
        var order = WriteOrder<String>()
        order.begin("a")
        order.land("a", at: moments[1])
        #expect(!order.answers(moments[0], for: "a"))
    }

    @Test("a read answers only for the keys whose writes landed before it was asked")
    func answeredKeys() async {
        let moments = await Stamps.taken(3)
        var order = WriteOrder<String>()
        order.land("a", at: moments[0])
        order.land("b", at: moments[2])
        order.begin("c")
        #expect(order.answered(by: moments[1], among: ["a", "b", "c", "d"]) == ["a", "d"])
    }

    @Test("a stale list keeps the marks of writes it did not see")
    func staleListKeepsMarks() async {
        let moments = await Stamps.taken(4)
        var order = WriteOrder<String>()
        order.begin("a")
        order.land("a", at: moments[1])
        order.begin("b")
        order.land("b", at: moments[2])
        #expect(order.shown(listed: ["b", "c"], over: ["a"], asked: moments[0]) == ["a", "c"])
        #expect(order.shown(listed: ["c"], over: ["a"], asked: moments[3]) == ["c"])
    }

    @Test("a write of several keys marks every key as being written, not only the first")
    func beginMarksEveryKey() {
        let clock = ReadClock()
        var order = WriteOrder<String>()

        _ = clock.begin(["a", "b", "c"], in: &order)
        let read = clock.now()

        #expect(order.answered(by: read, among: ["a", "b", "c", "d"]) == ["d"])
    }
}
