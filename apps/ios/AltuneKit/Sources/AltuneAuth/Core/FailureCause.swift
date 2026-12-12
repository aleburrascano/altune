import AltuneShared
import AltuneStrings

public enum FailureCause: Hashable, Sendable {
    case invalidCredentials
    case network
    case rateLimited
    case server
    case lockedOut
    case other
}

extension AuthFailure {
    public var cause: FailureCause {
        switch self {
        case .unreachable:
            return .network
        case .refused(let status, let code, _):
            return Self.cause(status: status, code: code)
        case .weakPassword, .unreadableReply, .storage, .cancelled:
            return .other
        }
    }

    private static func cause(status: Int, code: String?) -> FailureCause {
        switch code.flatMap(AuthErrorCode.init(rawValue:)) {
        case .invalidCredentials:
            return .invalidCredentials
        case .userBanned:
            return .lockedOut
        default:
            break
        }
        switch FailureKind(status: status) {
        case .rateLimited:
            return .rateLimited
        case .server, .timeout:
            return .server
        case .unauthorized, .notFound, .conflict, .rejected, .unknown:
            return .other
        }
    }
}

extension FailureCause {
    private static let specific: [FailureCause: String] = [
        .invalidCredentials: Strings.Account.Auth.CredentialsCheck.failed,
        .network: Strings.Account.Auth.Network.failed,
        .rateLimited: Strings.Account.Auth.TooManyAttempts.failed,
        .server: Strings.Account.Auth.ServerTrouble.failed,
        .lockedOut: Strings.Account.Auth.Suspended.failed,
    ]

    public func isWorded(by message: String) -> Bool {
        if let own = Self.specific[self] { return message == own }
        return !Self.specific.values.contains(message)
    }
}
