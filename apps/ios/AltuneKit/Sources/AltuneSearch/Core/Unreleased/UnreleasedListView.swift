import AltuneStrings

public struct UnreleasedListView: Equatable, Sendable {
    public let failure: String?
    public let isLoading: Bool
    public let count: String?
    public let emptyText: String?
    public let rows: [UnreleasedRowValue]
    public let isStillFinding: Bool
    public let isBudgetSpent: Bool

    package struct Reading: Equatable, Sendable {
        package var failure: String?
        package var isAsking = false
        package var emptyText = ""
        package var follow = PendingFollow.done
    }

    package init(
        list: UnreleasedList?, rows: [UnreleasedRowValue], _ read: (inout Reading) -> Void
    ) {
        var reading = Reading()
        read(&reading)
        let failure = reading.failure
        let follow = reading.follow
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
        isLoading = reading.isAsking
        guard list.isServed else {
            count = nil
            self.emptyText = nil
            self.rows = []
            isStillFinding = false
            self.isBudgetSpent = false
            return
        }
        count = Strings.Library.Tracks.count(count: rows.count)
        self.emptyText = rows.isEmpty && !list.isPending ? reading.emptyText : nil
        self.rows = rows
        isStillFinding = follow == .finding
        isBudgetSpent = follow == .budgetSpent
    }
}
