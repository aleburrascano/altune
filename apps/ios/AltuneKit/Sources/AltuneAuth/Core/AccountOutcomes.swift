import AltuneShared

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
    private static let refusedText =
        "It may have expired or already been used. Request a new one from the sign-in screen."
    private static let unreachableText =
        "We could not reach the server. Check your connection and open the link again."
    private static let signUpClosedText = "Sign-ups are closed right now."
    private static let expiredText =
        "This link has expired. Request a new one from the sign-in screen."

    public func failureMessage(for outcome: LinkOutcome) -> String? {
        switch outcome {
        case .landed:
            return nil
        case .unreachable:
            return Self.unreachableText
        case .refused:
            guard case .refused(let errorCode) = self else { return Self.refusedText }
            switch errorCode.flatMap(AuthErrorCode.init(rawValue:)) {
            case .signupDisabled: return Self.signUpClosedText
            case .otpExpired: return Self.expiredText
            default: return Self.refusedText
            }
        }
    }
}
