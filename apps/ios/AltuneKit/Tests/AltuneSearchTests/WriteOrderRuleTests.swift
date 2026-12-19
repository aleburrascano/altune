import AltuneSearch
import Testing

@Suite("Which reads may undo a write")
struct WriteOrderRuleTests {
    @Test("a read asked before a write lands does not answer for it")
    func earlierReadDoesNotAnswer() {
        var order = WriteOrder<String>()
        let early = ReadAsked(number: 1)
        order.begin("a")
        #expect(!order.answers(early, for: "a"))
        order.land("a", at: 2)
        #expect(!order.answers(early, for: "a"))
        #expect(order.answers(early, for: "b"))
    }

    @Test("a read asked after a write lands answers for it")
    func laterReadAnswers() {
        var order = WriteOrder<String>()
        order.begin("a")
        order.land("a", at: 1)
        #expect(order.answers(ReadAsked(number: 2), for: "a"))
    }

    @Test("a read asked while a write runs does not answer for it")
    func readDuringWrite() {
        var order = WriteOrder<String>()
        order.begin("a")
        let during = ReadAsked(number: 1)
        order.land("a", at: 2)
        #expect(!order.answers(during, for: "a"))
    }

    @Test("a read answers only for the keys whose writes landed before it was asked")
    func answeredKeys() {
        var order = WriteOrder<String>()
        order.land("a", at: 1)
        order.land("b", at: 3)
        order.begin("c")
        #expect(
            order.answered(by: ReadAsked(number: 2), among: ["a", "b", "c", "d"]) == ["a", "d"])
    }

    @Test("a stale list keeps the marks of writes it did not see")
    func staleListKeepsMarks() {
        var order = WriteOrder<String>()
        let early = ReadAsked(number: 1)
        order.begin("a")
        order.land("a", at: 2)
        order.begin("b")
        order.land("b", at: 3)
        let shown = order.shown(listed: ["b", "c"], over: ["a"], asked: early)
        #expect(shown == ["a", "c"])
        let late = ReadAsked(number: 4)
        #expect(order.shown(listed: ["c"], over: ["a"], asked: late) == ["c"])
    }
}
