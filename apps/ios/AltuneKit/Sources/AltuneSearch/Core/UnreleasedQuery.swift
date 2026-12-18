import AltuneStrings
import Foundation

public enum UnreleasedQuery {
    public static let maximumLength = 200
    public static let railLimit = 20
    public static let searchDebounceSeconds: TimeInterval = 0.25
    public static let pendingPollSeconds: TimeInterval = 10
    public static let pendingBudgetSeconds: TimeInterval = 180
    public static let maximumPendingPolls = Int(pendingBudgetSeconds / pendingPollSeconds)

    public static func normalized(_ raw: String) -> String {
        let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        return String(String.UnicodeScalarView(trimmed.unicodeScalars.prefix(maximumLength)))
    }

    public static func emptyText(for query: String) -> String {
        query.isEmpty
            ? Strings.Search.Unreleased.List.empty
            : Strings.Search.Unreleased.List.NoMatch.empty(query: query)
    }
}
