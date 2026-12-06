public enum SessionRead: Equatable, Sendable {
    case signedIn(Session)
    case signedOut(refusal: AuthFailure?)
    case unavailable(AuthFailure)
}

public enum AuthEvent: Equatable, Sendable {
    case signedIn(Session)
    case tokenRefreshed(Session)
    case signedOut
}
