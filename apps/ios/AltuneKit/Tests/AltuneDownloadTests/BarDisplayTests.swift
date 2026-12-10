import AltuneDownload
import AltuneTestCases
import Testing

@Suite(.timeLimit(.minutes(1)))
struct BarDisplayTests {
    @Test("every shared bar case reads the same")
    func shared() throws {
        let file = try TestCases.decode(CaseFile<BarCase>.self, at: "download/bar-display.json")
        #expect(!file.cases.isEmpty)
        for test in file.cases {
            let bar = BarDisplay(test.entries.map(\.parsed))
            #expect(bar.phase.rawValue == test.expect.phase, "\(test.name)")
            #expect(bar.activeIndex == test.expect.activeIndex, "\(test.name)")
            #expect(bar.count == test.expect.count, "\(test.name)")
            #expect(bar.heading == test.expect.heading, "\(test.name)")
            #expect(bar.label == test.expect.label, "\(test.name)")
        }
    }

    @Test("an empty bar does not crash and counts nothing")
    func empty() {
        let bar = BarDisplay([])
        #expect(bar.count < 1)
        #expect(bar.phase == .finding)
    }

    @Test("the list keeps the order tracks first appeared in, and a removed track leaves it")
    func order() throws {
        var state = LifecycleState.empty
        for id in ["b", "a", "c"] {
            state = try #require(Lifecycle.next(state, .started(trackID: id, meta: .none))).state
        }
        #expect(state.items.map(\.trackID) == ["b", "a", "c"])
        let progressed = LifecycleEvent.progressed(trackID: "b", phase: .downloading, meta: .none)
        state = try #require(Lifecycle.next(state, progressed)).state
        #expect(state.items.map(\.trackID) == ["b", "a", "c"])
        state = try #require(Lifecycle.next(state, .deleted(trackID: "b"))).state
        #expect(state.items.map(\.trackID) == ["a", "c"])
    }
}
