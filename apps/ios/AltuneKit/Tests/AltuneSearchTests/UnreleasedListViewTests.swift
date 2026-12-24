import AltuneSearch
import Testing

@Suite(
    "An artist's unreleased list shows loading, a failure, nothing, or its songs and count",
    .timeLimit(.minutes(1)))
struct UnreleasedListViewTests {
    private static let leak = UnreleasedRowValue(UnreleasedHit(identityKey: "leak", title: "Leak"))

    private func view(
        _ list: UnreleasedList?,
        rows: [UnreleasedRowValue] = [],
        _ fill: (inout UnreleasedListView.Reading) -> Void = { _ in }
    ) -> UnreleasedListView {
        UnreleasedListView(list: list, rows: rows) { reading in
            reading.emptyText = "None."
            fill(&reading)
        }
    }

    @Test("before any list, it loads, unless the first read failed")
    func beforeAList() {
        #expect(view(nil).isLoading)
        #expect(!view(nil) { $0.action = .failed("Couldn't load.") }.isLoading)
        #expect(view(nil).count == nil)
    }

    @Test("an unserved list shows its failure with no count, no empty text and no songs")
    func unserved() {
        let shown = view(.unserved) { $0.action = .failed("Unavailable.") }

        #expect(shown.failure == "Unavailable.")
        #expect(shown.count == nil)
        #expect(shown.emptyText == nil)
        #expect(shown.rows.isEmpty)
    }

    @Test("an answered empty list counts none and says why")
    func answeredEmpty() {
        let shown = view(UnreleasedList(items: []))

        #expect(shown.count == "0 songs")
        #expect(shown.emptyText == "None.")
    }

    @Test("a pending list says it is still finding, until its budget is spent")
    func pending() {
        let pending = UnreleasedList(items: [], outcome: .pending)

        #expect(view(pending) { $0.follow = .finding }.isStillFinding)
        #expect(view(pending) { $0.follow = .finding }.emptyText == nil)
        #expect(view(pending) { $0.follow = .budgetSpent }.isBudgetSpent)
        #expect(!view(pending) { $0.follow = .budgetSpent }.isStillFinding)
    }

    @Test("a list with songs shows them, counts them, and shows loading while asked again")
    func withSongs() {
        let shown = view(UnreleasedList(items: []), rows: [Self.leak]) {
            $0.action = .running(lastFailure: nil)
        }

        #expect(shown.rows == [Self.leak])
        #expect(shown.count == "1 song")
        #expect(shown.emptyText == nil)
        #expect(shown.isLoading)
    }
}
