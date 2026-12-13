import AltuneShared
import AltuneStrings
import Foundation

public enum AccountAction: Equatable, Sendable {
    case signUp
    case recover
    case updatePassword

    public var failureMessage: String {
        switch self {
        case .signUp: return Strings.Account.SignUp.failed
        case .recover: return Strings.Account.ResetRequest.failed
        case .updatePassword: return Strings.Account.NewPassword.failed
        }
    }
}

extension AuthFailure {
    public var userMessage: String {
        message(fallback: Strings.Account.Auth.Refused.failed)
    }

    public func userMessage(for action: AccountAction) -> String {
        message(fallback: action.failureMessage)
    }

    private func message(fallback: String) -> String {
        switch self {
        case .refused(let status, let code, _):
            return Self.refusalMessage(status: status, code: code, fallback: fallback)
        case .weakPassword(_, let reasons):
            guard !reasons.isEmpty else {
                return Strings.Account.Auth.WeakPassword.failed(
                    requirements: Strings.Account.PasswordRequirements.body)
            }
            let headline = Strings.Account.Auth.WeakPassword.failed(requirements: "")
                .trimmingCharacters(in: .whitespaces)
            return ([headline] + WeakPasswordReason.lines(for: reasons)).joined(separator: "\n")
        case .unreachable:
            return Strings.Account.Auth.Network.failed
        case .unreadableReply:
            return Strings.Account.Auth.Unreadable.failed
        case .storage:
            return Strings.Account.Auth.Storage.failed
        case .cancelled:
            return Strings.Error.Kind.Cancelled.body
        }
    }

    private static func refusalMessage(status: Int, code: String?, fallback: String) -> String {
        switch code.flatMap(AuthErrorCode.init(rawValue:)) {
        case .invalidCredentials:
            return Strings.Account.Auth.CredentialsCheck.failed
        case .emailNotConfirmed:
            return Strings.Account.Auth.EmailNotConfirmed.failed
        case .userBanned:
            return Strings.Account.Auth.Suspended.failed
        case .signupDisabled:
            return Strings.Account.Auth.SignUpClosed.failed
        default:
            return statusMessage(FailureKind(status: status), fallback: fallback)
        }
    }

    private static func statusMessage(_ kind: FailureKind, fallback: String) -> String {
        switch kind {
        case .rateLimited:
            return Strings.Account.Auth.TooManyAttempts.failed
        case .server, .timeout:
            return Strings.Account.Auth.ServerTrouble.failed
        case .unauthorized, .notFound, .conflict, .rejected, .unknown:
            return fallback
        }
    }
}
