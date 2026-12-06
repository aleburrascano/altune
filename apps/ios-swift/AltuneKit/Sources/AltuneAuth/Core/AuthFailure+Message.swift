import AltuneShared

extension AuthFailure {
    public var userMessage: String {
        switch self {
        case .refused(let status, let code, _):
            return Self.refusalMessage(status: status, code: code)
        case .weakPassword(let message):
            return message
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

    private static func refusalMessage(status: Int, code: String?) -> String {
        switch code {
        case "invalid_credentials":
            return "That email and password don't match. Check them and try again."
        case "email_not_confirmed":
            return "Confirm your email address from the message we sent, then sign in."
        case "user_banned":
            return "This account is suspended."
        default:
            return statusMessage(FailureKind(status: status))
        }
    }

    private static func statusMessage(_ kind: FailureKind) -> String {
        switch kind {
        case .rateLimited:
            return "Too many attempts. Wait a minute, then try again."
        case .server, .timeout:
            return "Altune is having trouble right now. Try again in a moment."
        case .unauthorized, .notFound, .conflict, .rejected, .unknown:
            return "Altune refused the request. Check your details and try again."
        }
    }
}
