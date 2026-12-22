import AltuneSearch
import Testing

@Suite("A pending unreleased list is followed until its budget is spent", .timeLimit(.minutes(1)))
struct PendingFollowTests {
    @Test("a list that is not pending is done, whatever the polls")
    func notPending() {
        #expect(PendingFollow(isPending: false, polls: 0) == .done)
        #expect(PendingFollow(isPending: false, polls: 99) == .done)
        #expect(!PendingFollow.done.isFinding)
    }

    @Test("a pending list is still finding until the last poll, then its budget is spent")
    func pending() {
        let last = UnreleasedQuery.maximumPendingPolls

        #expect(PendingFollow(isPending: true, polls: 0) == .finding)
        #expect(PendingFollow(isPending: true, polls: last - 1) == .finding)
        #expect(PendingFollow(isPending: true, polls: last) == .budgetSpent)
        #expect(PendingFollow.finding.isFinding)
        #expect(!PendingFollow.budgetSpent.isFinding)
    }
}
