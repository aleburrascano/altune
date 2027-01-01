import AltuneStrings

public struct UnreleasedList: Equatable, ListedHits {
    package static let unserved = UnreleasedList(items: [], outcome: .failed)

    package let items: [UnreleasedHit]
    package let count: Int
    let outcome: ProviderOutcome

    package init(
        items: [UnreleasedHit], count: Int? = nil, outcome: ProviderOutcome = .answered
    ) {
        self.items = items
        self.count = count ?? items.count
        self.outcome = outcome
    }

    package var isPending: Bool {
        outcome == .pending
    }

    package var hits: [Hit] {
        items.map(\.saveHit)
    }

    package var unservedText: String? {
        isServed ? nil : Strings.Search.Unreleased.Unavailable.failed
    }

    package var isServed: Bool {
        switch outcome {
        case .answered, .pending:
            return true
        case .failed:
            return false
        }
    }
}
