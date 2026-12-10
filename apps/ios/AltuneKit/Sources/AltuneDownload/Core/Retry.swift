import AltuneShared

/// Why a retry did not start a download.
public enum RetryRefusal: Equatable, Sendable, CaseIterable {
    case alreadyRunning
    case notFailed
    case coolingDown
    case rateLimited
    case paused
    case unavailable
    case notFound
    case signedOut
    case offline
    case timeout
    case server
    case unknown
}

public enum RetryOutcome: Equatable, Sendable {
    case started
    case refused(RetryRefusal)
}

/// What went wrong when a retry could not be sent or was not accepted.
public enum RetryFailure: Equatable, Sendable {
    /// The request never reached the server (no connection).
    case offline
    /// The server answered with this problem `code` (nil when it sent none) and this kind.
    case answered(code: String?, kind: FailureKind)
    /// The server did not answer in time.
    case noAnswer
}

extension RetryRefusal {
    private static let byCode: [String: RetryRefusal] = [
        "acquisition.job_in_flight": .alreadyRunning,
        "download.job_in_flight": .alreadyRunning,
        "acquisition.retry_not_failed": .notFailed,
        "download.retry_not_failed": .notFailed,
        "acquisition.cooldown_active": .coolingDown,
        "download.cooldown_active": .coolingDown,
        "auth.throttled": .rateLimited,
        "acquisition.shutting_down": .paused,
        "download.shutting_down": .paused,
        "acquisition.paused": .paused,
        "download.paused": .paused,
        "auth.unavailable": .unavailable,
    ]

    /// A documented problem code wins over the bare status kind.
    public init(_ failure: RetryFailure) {
        switch failure {
        case .offline:
            self = .offline
        case .noAnswer:
            self = .timeout
        case .answered(let code, let kind):
            self = code.flatMap { Self.byCode[$0] } ?? Self(kind: kind)
        }
    }

    private init(kind: FailureKind) {
        switch kind {
        case .timeout: self = .timeout
        case .unauthorized: self = .signedOut
        case .notFound: self = .notFound
        case .rateLimited: self = .rateLimited
        case .server: self = .server
        case .conflict, .rejected, .unknown: self = .unknown
        }
    }

    /// What to tell the person, and what to do next. No status number appears in it.
    public var message: String {
        switch self {
        case .alreadyRunning:
            "This track is already being downloaded. Watch the downloads bar for progress."
        case .notFailed:
            "This track is no longer marked as failed, so there is nothing to retry."
        case .coolingDown:
            "This track was tried a moment ago and is cooling down. Wait a little, then retry."
        case .rateLimited:
            "Too many retries just now. Wait a moment, then retry."
        case .paused:
            "Downloads are paused or restarting on the server. Retry later."
        case .unavailable:
            "The service is unavailable right now. Retry in a moment."
        case .notFound:
            "This track is no longer in your library."
        case .signedOut:
            "Your session has ended. Sign in again, then retry."
        case .offline:
            """
            You seem to be offline, so the retry may not have been sent. \
            Check the connection, then retry.
            """
        case .timeout:
            """
            The server took too long to answer, so the retry may or may not have started. \
            Check the downloads bar before retrying again.
            """
        case .server, .unknown:
            "The server could not restart this download. Retry in a moment."
        }
    }
}
