import Foundation

public enum UnreleasedQuery {
    public static let maximumLength = 200
    public static let railLimit = 20
    public static let searchDebounceSeconds: TimeInterval = 0.25
    public static let pendingPollSeconds: TimeInterval = 10
    public static let pendingBudgetSeconds: TimeInterval = 180
    public static let maximumPendingPolls = Int(pendingBudgetSeconds / pendingPollSeconds)

    /// The text sent as `q`: trimmed, and no longer than the server takes. Empty means no filter.
    public static func normalized(_ raw: String) -> String {
        let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        return String(trimmed.prefix(maximumLength))
    }

    public static func emptyText(for query: String) -> String {
        query.isEmpty ? "No playable tracks for this artist." : "No matches for “\(query)”."
    }
}
