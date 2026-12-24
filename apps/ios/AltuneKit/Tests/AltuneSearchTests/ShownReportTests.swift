import AltuneSearch
import Testing

@Suite("Results are reported shown once per search, when they have rows", .timeLimit(.minutes(1)))
struct ShownReportTests {
    private let first = Fixture.page([Fixture.track("t1")]) { $0.searchID = "s1" }

    @Test("a tracked search with rows not yet reported is due")
    func due() {
        #expect(ShownReport.due(on: first, hasHits: true, reported: nil) == "s1")
        #expect(ShownReport.due(on: first, hits: [Fixture.track("t1")], reported: nil) == "s1")
    }

    @Test("a reported search, an empty one, or an untracked one is not due")
    func notDue() {
        #expect(ShownReport.due(on: first, hasHits: true, reported: "s1") == nil)
        #expect(ShownReport.due(on: first, hasHits: false, reported: nil) == nil)
        #expect(ShownReport.due(on: first, hits: [], reported: nil) == nil)
        #expect(ShownReport.due(on: nil, hasHits: true, reported: nil) == nil)
        let untracked = Fixture.page([Fixture.track("t1")]) { $0.searchID = nil }
        #expect(ShownReport.due(on: untracked, hasHits: true, reported: nil) == nil)
    }
}
