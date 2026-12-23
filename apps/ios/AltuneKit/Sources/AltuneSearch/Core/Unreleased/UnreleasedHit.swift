import AltuneStrings
import Foundation

package struct UnreleasedVersion: Equatable, Sendable {
    let title: String
    let label: String?
    let quality: String?

    package init(title: String, label: String? = nil, quality: String? = nil) {
        self.title = title
        self.label = label
        self.quality = quality
    }
}

public struct UnreleasedHit: Equatable, Sendable {
    let identityKey: IdentityKey
    public let title: String
    package var artistName: String?
    package var coverURL: URL?
    package var releaseDate: String?
    package var quality: String?
    package var versions: [UnreleasedVersion] = []
    package var openURL: URL?
    package var openHost: String?
    package var offStreaming: Bool = false
    package var geniusURL: URL?
    package var bestVersionTitle: String?
    package var audioLinks: [HitSource] = []
    package var ownership: Ownership?

    package init(identityKey: IdentityKey, title: String, _ fill: (inout Self) -> Void = { _ in }) {
        self.identityKey = identityKey
        self.title = title
        fill(&self)
    }
}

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
