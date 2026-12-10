import AltuneShared

public enum AuthFailure: Error, Equatable, Sendable {
    case refused(status: Int, code: String?, message: String)
    case weakPassword(message: String)
    case unreachable(message: String)
    case unreadableReply(status: Int)
    case storage(message: String)
    case cancelled
}

extension AuthFailure {
    var endsSession: Bool {
        switch self {
        case .refused(let status, _, _):
            switch FailureKind(status: status) {
            case .server, .rateLimited, .timeout:
                return false
            case .unauthorized, .notFound, .conflict, .rejected, .unknown:
                return true
            }
        case .weakPassword, .unreachable, .unreadableReply, .storage, .cancelled:
            return false
        }
    }

    /// The server could not be reached or could not answer: nothing was decided, so a one-time
    /// credential the request carried is still unspent and the request can be repeated.
    var isNetwork: Bool {
        switch self {
        case .unreachable:
            return true
        case .refused(let status, _, _):
            return FailureKind(status: status) == .server
        case .weakPassword, .unreadableReply, .storage, .cancelled:
            return false
        }
    }

    var meansSessionAlreadyGone: Bool {
        guard case .refused(let status, _, _) = self else { return false }
        switch FailureKind(status: status) {
        case .unauthorized, .notFound:
            return true
        case .timeout, .rateLimited, .conflict, .server, .rejected, .unknown:
            return false
        }
    }
}
