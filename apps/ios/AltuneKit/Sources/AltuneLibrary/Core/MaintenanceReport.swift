import AltuneShared

public enum MaintenanceFailureCause: Equatable, Sendable {
    case network
    case server
    case sessionExpired

    public init(_ failure: RequestFailure) {
        switch failure {
        case .offline, .timedOut, .refused(.timeout):
            self = .network
        case .refused(.unauthorized):
            self = .sessionExpired
        default:
            self = .server
        }
    }
}

public enum MaintenanceReport: Equatable, Sendable {
    case cleared
    case backfilled(updated: Int, scanned: Int)
    case failed(MaintenanceFailureCause)
}
