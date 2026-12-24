import Foundation

package struct PollBudget: Sendable {
    let intervalSeconds: TimeInterval
    let maximumLooks: Int

    package static let acquisition = PollBudget(intervalSeconds: 5, maximumLooks: Int(180 / 5))
    static let pendingUnreleased = PollBudget(
        intervalSeconds: UnreleasedQuery.pendingPollSeconds, maximumLooks: 1)

    package static func starts(isPolling: Bool, isWanted: Bool) -> Bool {
        !isPolling && isWanted
    }

    package func continues(isCancelled: Bool, isWanted: Bool, looks: Int) -> Bool {
        !isCancelled && isWanted && looks < maximumLooks
    }
}
