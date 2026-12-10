public enum FailureKind: Equatable, Sendable {
    case unauthorized
    case notFound
    case timeout
    case rateLimited
    case conflict
    case server
    case rejected
    case unknown
}

extension FailureKind {
    private static let unauthorizedStatus = 401
    private static let forbiddenStatus = 403
    private static let notFoundStatus = 404
    private static let requestTimeoutStatus = 408
    private static let conflictStatus = 409
    private static let goneStatus = 410
    private static let tooManyRequestsStatus = 429
    private static let clientErrorFloor = 400
    private static let serverErrorFloor = 500

    public init(status: Int) {
        switch status {
        case Self.unauthorizedStatus, Self.forbiddenStatus:
            self = .unauthorized
        case Self.notFoundStatus, Self.goneStatus:
            self = .notFound
        case Self.requestTimeoutStatus:
            self = .timeout
        case Self.tooManyRequestsStatus:
            self = .rateLimited
        case Self.conflictStatus:
            self = .conflict
        case Self.serverErrorFloor...:
            self = .server
        case Self.clientErrorFloor...:
            self = .rejected
        default:
            self = .unknown
        }
    }
}
