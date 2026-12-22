import AltuneSearch
import AltuneSearchTesting
import Testing

@MainActor
@Suite("Which reads may undo a write", .timeLimit(.minutes(1)))
struct WriteOrderRuleTests {
    @Test("a read asked before a write lands does not answer for it")
    func earlierReadDoesNotAnswer() async {
        let moments = await Stamps.taken(2)
        var order = WriteOrder<String>()
        order.begin("a")
        #expect(!order.answers(moments[0], for: "a"))
        order.land(["a"], at: moments[1], oldestOpenRead: moments[0])
        #expect(!order.answers(moments[0], for: "a"))
        #expect(order.answers(moments[0], for: "b"))
    }

    @Test("a read asked after a write lands answers for it")
    func laterReadAnswers() async {
        let moments = await Stamps.taken(2)
        var order = WriteOrder<String>()
        order.begin("a")
        order.land(["a"], at: moments[0], oldestOpenRead: moments[1])
        #expect(order.answers(moments[1], for: "a"))
    }

    @Test("a read asked while a write runs does not answer for it")
    func readDuringWrite() async {
        let moments = await Stamps.taken(2)
        var order = WriteOrder<String>()
        order.begin("a")
        order.land(["a"], at: moments[1], oldestOpenRead: moments[0])
        #expect(!order.answers(moments[0], for: "a"))
    }

    @Test("a read answers only for the keys whose writes landed before it was asked")
    func answeredKeys() async {
        let moments = await Stamps.taken(3)
        var order = WriteOrder<String>()
        order.land(["a"], at: moments[0], oldestOpenRead: moments[1])
        order.land(["b"], at: moments[2], oldestOpenRead: moments[1])
        order.begin("c")
        #expect(order.answered(by: moments[1], among: ["a", "b", "c", "d"]) == ["a", "d"])
    }

    @Test("a stale list keeps the marks of writes it did not see")
    func staleListKeepsMarks() async {
        let moments = await Stamps.taken(4)
        var order = WriteOrder<String>()
        order.begin("a")
        order.land(["a"], at: moments[1], oldestOpenRead: moments[0])
        order.begin("b")
        order.land(["b"], at: moments[2], oldestOpenRead: moments[0])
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

    @Test(
        "forgetting landings changes no answer for a read still open, nor for a later one",
        arguments: Seeded.numbers(seed: 811, count: 40, in: 0...1_000_000)
    )
    func forgettingKeepsAnswers(seed: Int) {
        var random = Seeded(seed: UInt64(seed))
        let clock = ReadClock()
        let keys = Array(0..<4)
        var pruned = WriteOrder<Int>()
        var kept = WriteOrder<Int>()
        let first = clock.now()
        var open: [ReadAsked] = []

        for _ in 0..<80 {
            switch Int.random(in: 0..<3, using: &random) {
            case 0:
                open.append(clock.ask())
            case 1 where !open.isEmpty:
                clock.settle(open.remove(at: Int.random(in: open.indices, using: &random)))
            default:
                let key = keys.randomElement(using: &random) ?? 0
                _ = clock.begin([key], in: &pruned)
                kept.begin(key)
                let landing = clock.now()
                pruned.land([key], at: landing, oldestOpenRead: clock.oldestOpenRead)
                kept.land([key], at: landing, oldestOpenRead: first)
            }
            for read in open {
                #expect(
                    pruned.answered(by: read, among: keys) == kept.answered(by: read, among: keys))
            }
        }
        let later = clock.now()

        #expect(pruned.answered(by: later, among: keys) == kept.answered(by: later, among: keys))
    }
}

@MainActor
@Suite(
    "A write order keeps a landing only while a read asked before it is open",
    .timeLimit(.minutes(1)))
struct WriteOrderBoundTests {
    @Test("an order whose writes all landed with no read open holds nothing")
    func landingWithNoReadOpenKeepsNothing() {
        let clock = ReadClock()
        var order = WriteOrder<String>()
        _ = clock.begin(["a", "b"], in: &order)

        clock.land(["a", "b"], in: &order)

        #expect(order == WriteOrder())
    }

    @Test("a landing is forgotten once every open read was asked after it")
    func landingOlderThanEveryOpenReadIsForgotten() async {
        let moments = await Stamps.taken(4)
        var landedBoth = WriteOrder<String>()
        landedBoth.begin("a")
        landedBoth.land(["a"], at: moments[1], oldestOpenRead: moments[0])
        landedBoth.begin("b")
        var landedOnlyB = WriteOrder<String>()
        landedOnlyB.begin("b")

        landedBoth.land(["b"], at: moments[3], oldestOpenRead: moments[2])
        landedOnlyB.land(["b"], at: moments[3], oldestOpenRead: moments[2])

        #expect(landedBoth == landedOnlyB)
    }

    @Test("a clock whose reads have all ended has no oldest open read")
    func endedReadsLeaveNoneOpen() async {
        let clock = ReadClock()

        await clock.read { _ in await clock.read { _ in } }

        #expect(clock.oldestOpenRead == nil)
    }
}
