import AltuneSearch
import Testing

@Suite("A read line holds one waiting read for each place that asks", .timeLimit(.minutes(1)))
struct ReadLineTests {
    @Test("a read asked while none runs reads at once, and one asked while one runs waits")
    func readsOrWaits() {
        var line = ReadLine<String>()

        #expect(line.ask(at: "reload") == .reads)
        #expect(line.ask(at: "reload") == .waits(1))
    }

    @Test("a waiting read takes the turn when the running read ends, and the line then rests")
    func waiterTakesTheTurn() {
        var line = ReadLine<String>()
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")

        let first = line.endRead()
        let second = line.endRead()

        #expect(first == ReadHandOff(ending: [], next: 1))
        #expect(second == ReadHandOff(ending: [], next: nil))
        #expect(line.ask(at: "reload") == .reads)
    }

    @Test("asks from one place while it waits join it: the newest reads, the others end with it")
    func askersJoinTheWaitingRead() {
        var line = ReadLine<String>()
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")

        let first = line.endRead()
        let second = line.endRead()

        #expect(first == ReadHandOff(ending: [], next: 3))
        #expect(second == ReadHandOff(ending: [1, 2], next: nil))
    }

    @Test("asks from other places keep a place each, in the order they first asked")
    func otherPlacesKeepTheirOwn() {
        var line = ReadLine<String>()
        _ = line.ask(at: "reload")
        _ = line.ask(at: "save")
        _ = line.ask(at: "clear")
        _ = line.ask(at: "save")

        let turns = (0..<3).map { _ in line.endRead() }

        #expect(
            turns == [
                ReadHandOff(ending: [], next: 3),
                ReadHandOff(ending: [1], next: 2),
                ReadHandOff(ending: [], next: nil),
            ])
    }

    @Test("a waiter that leaves takes its place out of the line")
    func leavingRemovesThePlace() {
        var line = ReadLine<String>()
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")

        line.leave(1)

        #expect(line.endRead() == ReadHandOff(ending: [], next: nil))
    }

    @Test("the newest of a waiting read leaving hands the read to the one before it")
    func newestLeavingHandsOn() {
        var line = ReadLine<String>()
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")

        line.leave(2)

        #expect(line.endRead() == ReadHandOff(ending: [], next: 1))
        #expect(line.endRead() == ReadHandOff(ending: [], next: nil))
    }

    @Test("a joined read that leaves while the read it joined runs is not ended twice")
    func riderLeavingDuringTheRead() {
        var line = ReadLine<String>()
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")
        _ = line.endRead()

        line.leave(1)

        #expect(line.endRead() == ReadHandOff(ending: [], next: nil))
    }

    @Test(
        "a read cancelled while it runs hands the turn to the reads that joined it, ahead of the line"
    )
    func cancelledReadHandsOnToItsJoiners() {
        var line = ReadLine<String>()
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")
        _ = line.endRead()
        _ = line.ask(at: "save")
        _ = line.ask(at: "reload")

        let afterCancel = line.cancelRead()
        let afterRejoined = line.endRead()

        #expect(afterCancel == ReadHandOff(ending: [], next: 4))
        #expect(afterRejoined == ReadHandOff(ending: [1], next: 3))
        #expect(line.endRead() == ReadHandOff(ending: [], next: nil))
    }

    @Test(
        "however many reads are asked while one runs, each place reads at most once and every asker ends once",
        arguments: Seeded.numbers(seed: 4_211, count: 40, in: 0...1_000_000)
    )
    func linesStayBounded(seed: Int) {
        var random = Seeded(seed: UInt64(seed))
        let places = ["reload", "save", "clear"]
        var line = ReadLine<String>()
        _ = line.ask(at: "reload")
        var waiting: [ReadMember] = []
        for _ in 0..<Int.random(in: 1...60, using: &random) {
            if case .waits(let member) = line.ask(at: places.randomElement(using: &random) ?? "") {
                waiting.append(member)
            }
        }

        var reads = 0
        var answered: [ReadMember] = []
        while true {
            let handOff = line.endRead()
            answered += handOff.ending
            guard let next = handOff.next else { break }
            reads += 1
            answered.append(next)
        }

        #expect(reads <= places.count)
        #expect(answered.count == waiting.count)
        #expect(Set(answered) == Set(waiting))
    }

    @Test("a place counts the asks that wait there, riders too, but never the read that runs")
    func countsWhoWaitsAtAPlace() {
        var line = ReadLine<String>()
        _ = line.ask(at: "reload")
        let whileOneReads = line.waiting(at: "reload")
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")
        _ = line.ask(at: "save")
        let beforeHandOff = [line.waiting(at: "reload"), line.waiting(at: "save")]

        _ = line.endRead()
        let withRiders = [line.waiting(at: "reload"), line.waiting(at: "save")]
        _ = line.endRead()
        let afterRiders = [line.waiting(at: "reload"), line.waiting(at: "save")]

        #expect(whileOneReads == 0)
        #expect(beforeHandOff == [2, 1])
        #expect(withRiders == [1, 1])
        #expect(afterRiders == [0, 0])
    }

    @Test("an ask that leaves the line is no longer counted at its place")
    func leaverIsNotCounted() {
        var line = ReadLine<String>()
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")
        _ = line.ask(at: "reload")

        line.leave(2)

        #expect(line.waiting(at: "reload") == 1)
    }
}
