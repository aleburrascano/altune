package enum PendingFollow: Equatable, Sendable {
    case done
    case finding
    case budgetSpent

    package var isFinding: Bool {
        self == .finding
    }

    package init(isPending: Bool, polls: Int) {
        if !isPending {
            self = .done
        } else if polls >= UnreleasedQuery.maximumPendingPolls {
            self = .budgetSpent
        } else {
            self = .finding
        }
    }
}
