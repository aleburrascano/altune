import Foundation

enum RenewalSchedule {
    static let expiryMarginSeconds: TimeInterval = 90
    static let minimumDelaySeconds: TimeInterval = 30
    static let retryDelaySeconds: TimeInterval = minimumDelaySeconds

    static func isFresh(_ session: Session, at now: Date) -> Bool {
        session.expiresAt.addingTimeInterval(-expiryMarginSeconds) > now
    }

    static func renewalDelaySeconds(for session: Session, at now: Date) -> TimeInterval {
        let renewAt = session.expiresAt.addingTimeInterval(-expiryMarginSeconds)
        return max(minimumDelaySeconds, renewAt.timeIntervalSince(now))
    }
}
