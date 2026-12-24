import AltuneShared
import AltuneStrings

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

    var changesLibrary: Bool {
        switch self {
        case .started: true
        case .refused(let refusal): refusal.isTrackGone
        }
    }
}

package enum RetryError: Equatable, Sendable {
    case offline
    case answered(code: String?, kind: FailureKind)
    case noAnswer
}

extension RetryRefusal {
    private static let byCode: [ApiErrorCode: RetryRefusal] = [
        .acquisitionJobInFlight: .alreadyRunning,
        .downloadJobInFlight: .alreadyRunning,
        .acquisitionRetryNotFailed: .notFailed,
        .downloadRetryNotFailed: .notFailed,
        .acquisitionCooldownActive: .coolingDown,
        .downloadCooldownActive: .coolingDown,
        .authThrottled: .rateLimited,
        .acquisitionShuttingDown: .paused,
        .downloadShuttingDown: .paused,
        .acquisitionPaused: .paused,
        .downloadPaused: .paused,
        .authUnavailable: .unavailable,
        .serviceUnavailable: .unavailable,
    ]

    package init(_ error: RetryError) {
        switch error {
        case .offline:
            self = .offline
        case .noAnswer:
            self = .timeout
        case .answered(let code, let kind):
            let byCode = code.flatMap(ApiErrorCode.init(rawValue:)).flatMap { Self.byCode[$0] }
            self = byCode ?? Self(kind: kind)
        }
    }

    private init(kind: FailureKind) {
        switch kind {
        case .timeout: self = .timeout
        case .unauthorized: self = .signedOut
        case .notFound: self = .notFound
        case .rateLimited: self = .rateLimited
        case .server, .conflict, .rejected, .unknown: self = .server
        }
    }

    var isTrackGone: Bool { self == .notFound }

    package var text: String {
        switch self {
        case .alreadyRunning: Strings.Download.Retry.AlreadyRunning.failed
        case .notFailed: Strings.Download.Retry.NotFailed.failed
        case .coolingDown: Strings.Download.Retry.CoolingDown.failed
        case .rateLimited: Strings.Download.Retry.RateLimited.failed
        case .paused: Strings.Download.Retry.Paused.failed
        case .unavailable: Strings.Download.Retry.Unavailable.failed
        case .notFound: Strings.Download.Retry.Gone.failed
        case .signedOut: Strings.Download.Retry.SignedOut.failed
        case .offline: Strings.Download.Retry.Offline.failed
        case .timeout: Strings.Download.Retry.Timeout.failed
        case .server: Strings.Download.Retry.Server.failed
        case .unknown: Strings.Download.Retry.failed(reason: Strings.Error.Kind.Unknown.body)
        }
    }
}
