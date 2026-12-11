import AltuneShared
import AltuneStrings

public enum SignUpOutcome: Equatable, Sendable {
    case signedIn(Session)
    case awaitingConfirmation
    case alreadyRegistered
}

public enum PasswordUpdateOutcome: Equatable, Sendable {
    case updated
    case updatedOtherSessionsRemain
}

public enum LinkLanding: Equatable, Sendable {
    case signedIn
    case recovery
}

public enum LinkOutcome: Equatable, Sendable {
    case landed(LinkLanding)
    case refused
    case unreachable
}

extension LinkIntent {
    public func failureMessage(for outcome: LinkOutcome) -> String? {
        switch outcome {
        case .landed:
            return nil
        case .unreachable:
            return Strings.Account.Link.Unreachable.failed
        case .refused:
            guard case .refused(let errorCode) = self else {
                return Strings.Account.Link.Refused.failed
            }
            switch errorCode.flatMap(AuthErrorCode.init(rawValue:)) {
            case .signupDisabled: return Strings.Account.Auth.SignUpClosed.failed
            case .otpExpired: return Strings.Account.Link.Expired.failed
            default: return Strings.Account.Link.Refused.failed
            }
        }
    }
}
