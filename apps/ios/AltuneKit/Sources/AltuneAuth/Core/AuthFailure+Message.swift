import AltuneShared

/// An account request whose failures have their own fallback words.
public enum AccountAction: Equatable, Sendable {
    case signUp
    case recover
    case updatePassword

    public var failureMessage: String {
        switch self {
        case .signUp: return "Couldn't create your account. Please try again."
        case .recover: return "Couldn't send the reset email. Please try again."
        case .updatePassword: return "Couldn't update your password. Please try again."
        }
    }
}

extension AuthFailure {
    private static let fallbackMessage =
        "Altune refused the request. Check your details and try again."

    public var userMessage: String {
        message(fallback: Self.fallbackMessage, weakPassword: nil)
    }

    /// The words for a failure of `action`: the same as `userMessage`, except that a refusal
    /// with no words of its own, and a weak password, are worded for the action.
    public func userMessage(for action: AccountAction) -> String {
        message(
            fallback: action.failureMessage,
            weakPassword: "Choose a stronger password. \(AccountFormText.passwordRequirementsHint)"
        )
    }

    private func message(fallback: String, weakPassword: String?) -> String {
        switch self {
        case .refused(let status, let code, _):
            return Self.refusalMessage(status: status, code: code, fallback: fallback)
        case .weakPassword(let message):
            return weakPassword ?? message
        case .unreachable:
            return "Can't reach Altune. Check your connection and try again."
        case .unreadableReply:
            return "Altune sent a reply this app can't read. Try again, or update the app."
        case .storage:
            return "This device couldn't save the session. Try again."
        case .cancelled:
            return "The request was cancelled."
        }
    }

    private static func refusalMessage(status: Int, code: String?, fallback: String) -> String {
        switch code {
        case "invalid_credentials":
            return "That email and password don't match. Check them and try again."
        case "email_not_confirmed":
            return "Confirm your email address from the message we sent, then sign in."
        case "user_banned":
            return "This account is suspended."
        case "signup_disabled":
            return "Sign-ups are closed right now."
        default:
            return statusMessage(FailureKind(status: status), fallback: fallback)
        }
    }

    private static func statusMessage(_ kind: FailureKind, fallback: String) -> String {
        switch kind {
        case .rateLimited:
            return "Too many attempts. Wait a minute, then try again."
        case .server, .timeout:
            return "Altune is having trouble right now. Try again in a moment."
        case .unauthorized, .notFound, .conflict, .rejected, .unknown:
            return fallback
        }
    }
}
