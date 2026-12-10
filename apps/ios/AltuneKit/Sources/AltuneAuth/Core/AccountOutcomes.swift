/// What the server did with a sign-up. `alreadyRegistered` is told apart so the form can word
/// it like any other failure (`AccountAction.signUp.failureMessage`) and never say that the
/// address has an account.
public enum SignUpOutcome: Equatable, Sendable {
    case signedIn(Session)
    case awaitingConfirmation
    case alreadyRegistered
}

public enum PasswordUpdateOutcome: Equatable, Sendable {
    case updated
    /// The password changed but the other devices could not be signed out.
    case updatedOtherSessionsRemain
}

public enum LinkLanding: Equatable, Sendable {
    case signedIn
    /// A recovery link was spent: the person is signed in to choose a new password.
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

    /// The words for a link that did not land, or nil when it did. Nothing the link itself says
    /// is shown: only its error code picks one of these.
    public func failureMessage(for outcome: LinkOutcome) -> String? {
        switch outcome {
        case .landed:
            return nil
        case .unreachable:
            return Self.unreachableText
        case .refused:
            guard case .refused(let errorCode) = self else { return Self.refusedText }
            switch errorCode {
            case "signup_disabled": return Self.signUpClosedText
            case "otp_expired": return Self.expiredText
            default: return Self.refusedText
            }
        }
    }
}
