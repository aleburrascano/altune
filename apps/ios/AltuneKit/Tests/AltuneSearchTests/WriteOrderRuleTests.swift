import AltuneSearch
import Testing

@Suite("Which reads may undo a write")
struct WriteOrderRuleTests {
    @Test("a read asked before a write lands does not answer for it")
    func earlierReadDoesNotAnswer() {
        var order = WriteOrder<String>()
        let early = order.ask()
        order.begin("a")
        #expect(!order.answers(early, for: "a"))
        order.land("a")
        #expect(!order.answers(early, for: "a"))
        #expect(order.answers(early, for: "b"))
    }

    @Test("a read asked after a write lands answers for it")
    func laterReadAnswers() {
        var order = WriteOrder<String>()
        order.begin("a")
        order.land("a")
        let late = order.ask()
        #expect(order.answers(late, for: "a"))
    }

    @Test("a read asked while a write runs does not answer for it")
    func readDuringWrite() {
        var order = WriteOrder<String>()
        order.begin("a")
        let during = order.ask()
        order.land("a")
        #expect(!order.answers(during, for: "a"))
    }

    @Test("a stale list keeps the marks of writes it did not see")
    func staleListKeepsMarks() {
        var order = WriteOrder<String>()
        let early = order.ask()
        order.begin("a")
        order.land("a")
        order.begin("b")
        order.land("b")
        let shown = order.shown(listed: ["b", "c"], over: ["a"], asked: early)
        #expect(shown == ["a", "c"])
        let late = order.ask()
        #expect(order.shown(listed: ["c"], over: ["a"], asked: late) == ["c"])
    }
}
