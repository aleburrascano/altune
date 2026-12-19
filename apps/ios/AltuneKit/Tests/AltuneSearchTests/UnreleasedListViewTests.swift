import AltuneSearch
import Testing

@Suite("An artist's unreleased list shows loading, a failure, nothing, or its songs and count")
struct UnreleasedListViewTests {
    private static let leak = UnreleasedRowValue(UnreleasedHit(identityKey: "leak", title: "Leak"))

    private func view(
        _ list: UnreleasedList?,
        rows: [UnreleasedRowValue] = [],
        failure: String? = nil,
        isAsking: Bool = false,
        isBudgetSpent: Bool = false
    ) -> UnreleasedListView {
        UnreleasedListView(
            list: list, rows: rows, failure: failure, isAsking: isAsking, emptyText: "None.",
            isBudgetSpent: isBudgetSpent)
    }

    @Test("before any list, it loads, unless the first read failed")
    func beforeAList() {
        #expect(view(nil).isLoading)
        #expect(!view(nil, failure: "Couldn't load.").isLoading)
        #expect(view(nil).count == nil)
    }

    @Test("an unserved list shows its failure with no count, no empty text and no songs")
    func unserved() {
        let shown = view(.unserved, failure: "Unavailable.")

        #expect(shown.failure == "Unavailable.")
        #expect(shown.count == nil)
        #expect(shown.emptyText == nil)
        #expect(shown.rows.isEmpty)
    }

    @Test("an answered empty list counts none and says why")
    func answeredEmpty() {
        let shown = view(UnreleasedList(items: [], isPending: false))

        #expect(shown.count == "0 songs")
        #expect(shown.emptyText == "None.")
    }

    @Test("a pending list says it is still finding, until its budget is spent")
    func pending() {
        let pending = UnreleasedList(items: [], isPending: true)

        #expect(view(pending).isStillFinding)
        #expect(view(pending).emptyText == nil)
        #expect(view(pending, isBudgetSpent: true).isBudgetSpent)
        #expect(!view(pending, isBudgetSpent: true).isStillFinding)
        #expect(
            !view(UnreleasedList(items: [], isPending: false), isBudgetSpent: true).isBudgetSpent)
    }

    @Test("a list with songs shows them, counts them, and shows loading while asked again")
    func withSongs() {
        let shown = view(
            UnreleasedList(items: [], isPending: false), rows: [Self.leak], isAsking: true)

        #expect(shown.rows == [Self.leak])
        #expect(shown.count == "1 song")
        #expect(shown.emptyText == nil)
        #expect(shown.isLoading)
    }
}
