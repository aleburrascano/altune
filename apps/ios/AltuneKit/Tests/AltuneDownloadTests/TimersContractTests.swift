import AltuneShared
import Testing

@MainActor
@Suite("The hand-moved and the real timers behave alike", .timeLimit(.minutes(1)))
struct TimersContractTests {
    enum Kind: CaseIterable {
        case moved
        case real
    }

    @Test("a timer runs once after its wait, and a stopped one never", arguments: Kind.allCases)
    func runsOnceOrNever(kind: Kind) async {
        let clock = ManualScheduler()
        let timers: any Timers =
            switch kind {
            case .moved: clock
            case .real: SystemTimers(sleep: { _ in })
            }
        var ran: [String] = []

        _ = timers.after(milliseconds: 10) { ran.append("first") }
        let stop = timers.after(milliseconds: 10) { ran.append("stopped") }
        _ = timers.after(milliseconds: 20) { ran.append("last") }
        stop()
        #expect(ran.isEmpty)
        clock.advance(20)
        await eventually { ran.contains("last") }

        #expect(ran == ["first", "last"])
    }
}
