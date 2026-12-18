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

    public static func emptyText(for query: String) -> String {
        query.isEmpty
            ? Strings.Search.Unreleased.List.empty
            : Strings.Search.Unreleased.List.NoMatch.empty(query: query)
    }
}
