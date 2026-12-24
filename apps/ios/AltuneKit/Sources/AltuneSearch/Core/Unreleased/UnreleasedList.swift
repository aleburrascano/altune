import AltuneStrings

public struct UnreleasedList: Equatable, ListedHits {
    package static let unserved = UnreleasedList(items: [], outcome: .failed)

    let items: [UnreleasedHit]
    let outcome: ProviderOutcome

    package init(items: [UnreleasedHit], outcome: ProviderOutcome = .answered) {
        self.items = items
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
