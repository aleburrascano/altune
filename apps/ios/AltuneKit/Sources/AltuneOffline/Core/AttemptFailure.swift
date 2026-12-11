import AltuneShared

public enum DownloadFailure: Error, Equatable, Sendable {
    case transport
    case timedOut
    case status(Int)
    case diskFull
    case ioFailure
    case cancelled
}

public enum AttemptFailure: String, Error, Equatable, Sendable {
    case network
    case timedOut
    case server
    case expiredLink
    case notFound
    case signedOut
    case rejected
    case storageFull
    case disk
    case cancelled

    public var isRetryable: Bool {
        switch self {
        case .network, .timedOut, .server, .expiredLink:
            true
        case .notFound, .signedOut, .rejected, .storageFull, .disk, .cancelled:
            false
        }
    }

    public init(_ failure: RequestFailure) {
        switch failure {
        case .offline: self = .network
        case .timedOut: self = .timedOut
        case .cancelled: self = .cancelled
        case .unreadableReply: self = .rejected
        case .refused(let kind): self = Self.of(kind)
        }
    }

    private static func of(_ kind: FailureKind) -> AttemptFailure {
        switch kind {
        case .timeout: .timedOut
        case .rateLimited, .server: .server
        case .notFound: .notFound
        case .unauthorized: .signedOut
        case .conflict, .rejected, .unknown: .rejected
        }
    }

    public init(_ failure: DownloadFailure) {
        switch failure {
        case .transport: self = .network
        case .timedOut: self = .timedOut
        case .cancelled: self = .cancelled
        case .diskFull, .ioFailure: self = .disk
        case .status(let status): self = Self.of(status: status)
        }
    }

    private static let unauthorizedStatus = 401
    private static let forbiddenStatus = 403
    private static let notFoundStatus = 404
    private static let goneStatus = 410
    private static let requestTimeoutStatus = 408
    private static let tooManyRequestsStatus = 429
    private static let serverErrorFloor = 500

    private static func of(status: Int) -> AttemptFailure {
        switch status {
        case unauthorizedStatus, forbiddenStatus: .expiredLink
        case notFoundStatus, goneStatus: .notFound
        case requestTimeoutStatus: .timedOut
        case tooManyRequestsStatus, serverErrorFloor...: .server
        default: .rejected
        }
    }
}
