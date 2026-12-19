import AltuneStrings

public struct UnreleasedListView: Equatable, Sendable {
    public let failure: String?
    public let isLoading: Bool
    public let count: String?
    public let emptyText: String?
    public let rows: [UnreleasedRowValue]
    public let isStillFinding: Bool
    public let isBudgetSpent: Bool

    package init(
        list: UnreleasedList?,
        rows: [UnreleasedRowValue],
        failure: String?,
        isAsking: Bool,
        emptyText: String,
        isBudgetSpent: Bool
    ) {
        self.failure = failure
        guard let list else {
            isLoading = failure == nil
            count = nil
            self.emptyText = nil
            self.rows = []
            isStillFinding = false
            self.isBudgetSpent = false
            return
        }
        isLoading = isAsking
        guard list.isServed else {
            count = nil
            self.emptyText = nil
            self.rows = []
            isStillFinding = false
            self.isBudgetSpent = false
            return
        }
        count = Strings.Library.Tracks.count(count: rows.count)
        self.emptyText = rows.isEmpty && !list.isPending ? emptyText : nil
        self.rows = rows
        isStillFinding = list.isPending && !isBudgetSpent
        self.isBudgetSpent = list.isPending && isBudgetSpent
    }
}
