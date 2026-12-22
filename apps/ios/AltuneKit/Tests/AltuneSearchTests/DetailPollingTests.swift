import AltuneSearch
import Testing

@Suite("A detail page polls while its hit or a row is being found", .timeLimit(.minutes(1)))
struct DetailPollingTests {
    private let pending = Fixture.track("t1", owned: Fixture.owned(.pending))

    @Test("the page polls while the hit or a row is acquiring")
    func polls() {
        #expect(DetailPolling.keepsPolling(hit: pending, rows: nil))
        #expect(DetailPolling.keepsPolling(hit: nil, rows: [Fixture.track("t2"), pending]))
    }

    @Test("the page stops when nothing is acquiring")
    func stops() {
        #expect(!DetailPolling.keepsPolling(hit: Fixture.track("t1"), rows: [Fixture.track("t2")]))
        #expect(!DetailPolling.keepsPolling(hit: nil, rows: nil))
    }
}
