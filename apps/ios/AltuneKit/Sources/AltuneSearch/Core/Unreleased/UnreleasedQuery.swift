import AltuneStrings
import Foundation

package enum UnreleasedQuery {
    package static let maximumCodePoints = 200
    package static let railLimit = 20
    package static let searchDebounceSeconds: TimeInterval = 0.25
    package static let pendingPollSeconds: TimeInterval = 10
    package static let pendingBudgetSeconds: TimeInterval = 180
    package static let maximumPendingPolls = Int(pendingBudgetSeconds / pendingPollSeconds)

    package static func normalized(_ raw: String) -> String {
        let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        return String(String.UnicodeScalarView(trimmed.unicodeScalars.prefix(maximumCodePoints)))
    }

    package static func rail(_ items: [UnreleasedHit]) -> [UnreleasedHit] {
        Array(items.prefix(railLimit))
    }

    package static func isOther(_ text: String?, than query: String) -> Bool {
        text != query
    }

    package static func needsRead(isReading: Bool, shown: String?, query: String) -> Bool {
        !isReading && isOther(shown, than: query)
    }

    package static func commits(_ wanted: String, over query: String, hasArtist: Bool) -> Bool {
        isOther(wanted, than: query) && hasArtist
    }

    package static func showsLoading(
        isAsking: Bool, shownQuery: String?, query: String, askedByPerson: Bool
    ) -> Bool {
        isAsking && (shownQuery != query || askedByPerson)
    }

    package static func emptyText(for query: String) -> String {
        query.isEmpty
            ? Strings.Search.Unreleased.List.empty
            : Strings.Search.Unreleased.List.NoMatch.empty(query: query)
    }
}

package struct UnreleasedLoad: Equatable, Sendable {
    package let readsFirst: Bool
    package let goesOn: Bool

    package init(hasArtist: Bool, hasList: Bool) {
        readsFirst = hasArtist && !hasList
        goesOn = hasArtist && hasList
    }
}
