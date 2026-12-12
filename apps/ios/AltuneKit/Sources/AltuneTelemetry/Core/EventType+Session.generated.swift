extension EventType {
    private static let sessions: [EventType: SessionRequirement] = [
        .signinSubmitted: .anonymous,
        .oauthStarted: .anonymous,
        .oauthReturned: .anonymous,
        .oauthFinished: .anonymous,
        .signupSubmitted: .anonymous,
        .signupResult: .anonymous,
        .mailRequestSent: .anonymous,
        .mailHandoffReported: .anonymous,
        .recoverSubmitted: .anonymous,
        .checkEmailNoticeShown: .anonymous,
        .authLinkOpened: .anonymous,
        .linkOutcomeShown: .anonymous,
        .passwordSubmitted: .anonymous,
        .appOpened: .either,
        .sessionResolved: .either,
        .signedOutScreenShown: .anonymous,
        .processStarted: .either,
        .appUsable: .either,
        .firstFrame: .either,
    ]

    private static let anonymousWhen: [EventType: AnonymousWhen] = [
        .failureShown: AnonymousWhen(
            field: "area",
            values: [
                "signin",
                "signup",
                "recover",
                "link",
            ]
        ),
        .screenView: AnonymousWhen(
            field: "screen",
            values: [
                "sign_in",
                "sign_up",
                "forgot_password",
                "check_email",
                "link_failure",
                "auth_callback",
                "auth_confirm",
                "auth_recovery",
            ]
        ),
    ]

    public func session(payload: Payload?) -> SessionRequirement {
        guard let rule = Self.anonymousWhen[self],
            case .string(let value)? = payload?[rule.field],
            rule.values.contains(value)
        else {
            return Self.sessions[self] ?? .required
        }
        return .anonymous
    }
}
