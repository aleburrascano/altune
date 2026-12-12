public enum EventFailureShownArea: String, EventValue, Sendable {
    case signin
    case signup
    case recover
    case link
    case download
    case library
    case settings
}

public enum EventFailureShownCause: String, EventValue, Sendable {
    case invalidCredentials = "invalid_credentials"
    case network
    case rateLimited = "rate_limited"
    case server
    case lockedOut = "locked_out"
    case other
}

public enum SigninSubmittedStart: JourneyStart {
    public static let eventType = EventType.signinSubmitted
}

public protocol SessionEstablishedStarts: JourneyStart {}

extension OauthReturnedStart: SessionEstablishedStarts {}
extension PasswordSubmittedStart: SessionEstablishedStarts {}
extension SigninSubmittedStart: SessionEstablishedStarts {}

public enum OauthStartedStart: JourneyStart {
    public static let eventType = EventType.oauthStarted
}

public enum OauthReturnedStart: JourneyStart {
    public static let eventType = EventType.oauthReturned
}

public enum EventOauthFinishedFailureCause: String, EventValue, Sendable {
    case browserUnavailable = "browser_unavailable"
    case redirectLost = "redirect_lost"
    case codeRefused = "code_refused"
    case exchangeFailed = "exchange_failed"
}

public protocol OauthFinishedStarts: JourneyStart {}

extension OauthStartedStart: OauthFinishedStarts {}

public enum SignupSubmittedStart: JourneyStart {
    public static let eventType = EventType.signupSubmitted
}

public protocol SignupResultStarts: JourneyStart {}

extension SignupSubmittedStart: SignupResultStarts {}

extension ClientEvent {
    public static func buildFailureShown(
        area: EventFailureShownArea?? = nil,
        cause: EventFailureShownCause?? = nil,
        reasonMatchesCause: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .failureShown,
            payload: EventPayload.object([
                "area": EventPayload.field(area),
                "cause": EventPayload.field(cause),
                "reason_matches_cause": EventPayload.field(reasonMatchesCause),
            ])
        )
    }

    public static func beginSigninSubmitted(
        env: JourneyEnv
    ) -> StartedJourney<SigninSubmittedStart> {
        let journey = Journey<SigninSubmittedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .signinSubmitted,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildSessionEstablished(
        validateFormMs: Int?? = nil,
        tokenRequestMs: Int?? = nil,
        serverCheckPasswordMs: Int?? = nil,
        persistSessionMs: Int?? = nil,
        routeToLibraryMs: Int?? = nil,
        parseRedirectMs: Int?? = nil,
        codeExchangeRequestMs: Int?? = nil,
        serverExchangeMs: Int?? = nil,
        updateRequestMs: Int?? = nil,
        serverSetPasswordMs: Int?? = nil,
        parseLinkMs: Int?? = nil,
        verifyRequestMs: Int?? = nil,
        serverVerifyMs: Int?? = nil,
        routeMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .sessionEstablished,
            payload: EventPayload.object([
                "validate_form_ms": EventPayload.field(validateFormMs),
                "token_request_ms": EventPayload.field(tokenRequestMs),
                "server_check_password_ms": EventPayload.field(serverCheckPasswordMs),
                "persist_session_ms": EventPayload.field(persistSessionMs),
                "route_to_library_ms": EventPayload.field(routeToLibraryMs),
                "parse_redirect_ms": EventPayload.field(parseRedirectMs),
                "code_exchange_request_ms": EventPayload.field(codeExchangeRequestMs),
                "server_exchange_ms": EventPayload.field(serverExchangeMs),
                "update_request_ms": EventPayload.field(updateRequestMs),
                "server_set_password_ms": EventPayload.field(serverSetPasswordMs),
                "parse_link_ms": EventPayload.field(parseLinkMs),
                "verify_request_ms": EventPayload.field(verifyRequestMs),
                "server_verify_ms": EventPayload.field(serverVerifyMs),
                "route_ms": EventPayload.field(routeMs),
            ])
        )
    }

    public static func endSessionEstablished<Start: SessionEstablishedStarts>(
        journey: Journey<Start>,
        validateFormMs: Int?? = nil,
        tokenRequestMs: Int?? = nil,
        serverCheckPasswordMs: Int?? = nil,
        persistSessionMs: Int?? = nil,
        routeToLibraryMs: Int?? = nil,
        parseRedirectMs: Int?? = nil,
        codeExchangeRequestMs: Int?? = nil,
        serverExchangeMs: Int?? = nil,
        updateRequestMs: Int?? = nil,
        serverSetPasswordMs: Int?? = nil,
        parseLinkMs: Int?? = nil,
        verifyRequestMs: Int?? = nil,
        serverVerifyMs: Int?? = nil,
        routeMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .sessionEstablished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "validate_form_ms": EventPayload.field(validateFormMs),
                "token_request_ms": EventPayload.field(tokenRequestMs),
                "server_check_password_ms": EventPayload.field(serverCheckPasswordMs),
                "persist_session_ms": EventPayload.field(persistSessionMs),
                "route_to_library_ms": EventPayload.field(routeToLibraryMs),
                "parse_redirect_ms": EventPayload.field(parseRedirectMs),
                "code_exchange_request_ms": EventPayload.field(codeExchangeRequestMs),
                "server_exchange_ms": EventPayload.field(serverExchangeMs),
                "update_request_ms": EventPayload.field(updateRequestMs),
                "server_set_password_ms": EventPayload.field(serverSetPasswordMs),
                "parse_link_ms": EventPayload.field(parseLinkMs),
                "verify_request_ms": EventPayload.field(verifyRequestMs),
                "server_verify_ms": EventPayload.field(serverVerifyMs),
                "route_ms": EventPayload.field(routeMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func beginOauthStarted(
        env: JourneyEnv
    ) -> StartedJourney<OauthStartedStart> {
        let journey = Journey<OauthStartedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .oauthStarted,
                correlationID: journey.correlationID
            )
        )
    }

    public static func beginOauthReturned(
        env: JourneyEnv
    ) -> StartedJourney<OauthReturnedStart> {
        let journey = Journey<OauthReturnedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .oauthReturned,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildOauthFinished(
        signedIn: Bool?? = nil,
        cancelled: Bool?? = nil,
        failureCause: EventOauthFinishedFailureCause?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .oauthFinished,
            payload: EventPayload.object([
                "signed_in": EventPayload.field(signedIn),
                "cancelled": EventPayload.field(cancelled),
                "failure_cause": EventPayload.field(failureCause),
            ])
        )
    }

    public static func endOauthFinished<Start: OauthFinishedStarts>(
        journey: Journey<Start>,
        signedIn: Bool?? = nil,
        cancelled: Bool?? = nil,
        failureCause: EventOauthFinishedFailureCause?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .oauthFinished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "signed_in": EventPayload.field(signedIn),
                "cancelled": EventPayload.field(cancelled),
                "failure_cause": EventPayload.field(failureCause),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func beginSignupSubmitted(
        env: JourneyEnv
    ) -> StartedJourney<SignupSubmittedStart> {
        let journey = Journey<SignupSubmittedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .signupSubmitted,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildSignupResult(
        validateFormMs: Int?? = nil,
        signupRequestMs: Int?? = nil,
        serverCreateUserMs: Int?? = nil,
        mailHandoffMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .signupResult,
            payload: EventPayload.object([
                "validate_form_ms": EventPayload.field(validateFormMs),
                "signup_request_ms": EventPayload.field(signupRequestMs),
                "server_create_user_ms": EventPayload.field(serverCreateUserMs),
                "mail_handoff_ms": EventPayload.field(mailHandoffMs),
            ])
        )
    }

    public static func endSignupResult<Start: SignupResultStarts>(
        journey: Journey<Start>,
        validateFormMs: Int?? = nil,
        signupRequestMs: Int?? = nil,
        serverCreateUserMs: Int?? = nil,
        mailHandoffMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .signupResult,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "validate_form_ms": EventPayload.field(validateFormMs),
                "signup_request_ms": EventPayload.field(signupRequestMs),
                "server_create_user_ms": EventPayload.field(serverCreateUserMs),
                "mail_handoff_ms": EventPayload.field(mailHandoffMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }
}
