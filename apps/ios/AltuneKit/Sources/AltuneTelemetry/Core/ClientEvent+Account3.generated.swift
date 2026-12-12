public protocol SessionResolvedStarts: JourneyStart {}

extension AppOpenedStart: SessionResolvedStarts {}

public enum RefreshStartedStart: JourneyStart {
    public typealias Step = RefreshStartedStep
    public static let eventType = EventType.refreshStarted
}

public enum RefreshStartedStep: String, Sendable {
    case persistSessionMs = "persist_session_ms"
    case refreshRequestMs = "refresh_request_ms"
}

public enum EventRefreshDoneTrigger: String, EventValue, Sendable {
    case timer
    case resume
    case unauthorized
}

public protocol RefreshDoneStarts: JourneyStart {}

extension RefreshStartedStart: RefreshDoneStarts {}

public enum RefreshFailedStart: JourneyStart {
    public static let eventType = EventType.refreshFailed
}

public protocol SessionStateStarts: JourneyStart {}

extension RefreshFailedStart: SessionStateStarts {}

public enum SignoutConfirmedStart: JourneyStart {
    public typealias Step = SignoutConfirmedStep
    public static let eventType = EventType.signoutConfirmed
}

public enum SignoutConfirmedStep: String, Sendable {
    case clearLocalDataMs = "clear_local_data_ms"
    case routeToSignInMs = "route_to_sign_in_ms"
}

public protocol SignedOutScreenShownStarts: JourneyStart {}

extension SignoutConfirmedStart: SignedOutScreenShownStarts {}

public protocol SignoutFinishedStarts: JourneyStart {}

extension SignoutConfirmedStart: SignoutFinishedStarts {}

extension ClientEvent {
    private static let sessionResolvedStepLimits: [String: Int] = [
        "read_stored_session_ms": 86_400_000,
        "token_still_fresh_ms": 86_400_000,
        "refresh_request_ms": 86_400_000,
        "persist_session_ms": 86_400_000,
    ]

    public static func endSessionResolved<Start: SessionResolvedStarts>(
        journey: Journey<Start>,
        signedIn: Bool?? = nil,
        readStoredSessionMs: Int?? = nil,
        tokenStillFreshMs: Int?? = nil,
        refreshRequestMs: Int?? = nil,
        persistSessionMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .sessionResolved,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "signed_in": EventPayload.field(signedIn),
                "read_stored_session_ms": EventPayload.field(readStoredSessionMs),
                "token_still_fresh_ms": EventPayload.field(tokenStillFreshMs),
                "refresh_request_ms": EventPayload.field(refreshRequestMs),
                "persist_session_ms": EventPayload.field(persistSessionMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.sessionResolvedStepLimits)
    }

    public static func beginRefreshStarted(
        env: JourneyEnv
    ) -> StartedJourney<RefreshStartedStart> {
        let journey = Journey<RefreshStartedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .refreshStarted,
                correlationID: journey.correlationID
            )
        )
    }

    private static let refreshDoneStepLimits: [String: Int] = [
        "refresh_request_ms": 86_400_000,
        "persist_session_ms": 86_400_000,
    ]

    public static func endRefreshDone<Start: RefreshDoneStarts>(
        journey: Journey<Start>,
        refreshRequestMs: Int?? = nil,
        serverRotateTokenMs: Int?? = nil,
        persistSessionMs: Int?? = nil,
        refreshesPerHour: Int?? = nil,
        trigger: EventRefreshDoneTrigger?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .refreshDone,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "refresh_request_ms": EventPayload.field(refreshRequestMs),
                "server_rotate_token_ms": EventPayload.field(serverRotateTokenMs),
                "persist_session_ms": EventPayload.field(persistSessionMs),
                "refreshes_per_hour": EventPayload.field(refreshesPerHour),
                "trigger": EventPayload.field(trigger),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.refreshDoneStepLimits)
    }

    public static func beginRefreshFailed(
        env: JourneyEnv,
        transientFailure: Bool?? = nil
    ) -> StartedJourney<RefreshFailedStart> {
        let journey = Journey<RefreshFailedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .refreshFailed,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "transient_failure": EventPayload.field(transientFailure)
                ])
            )
        )
    }

    public static func endSessionState<Start: SessionStateStarts>(
        journey: Journey<Start>,
        sessionKept: Bool?? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        return ClientEvent(
            type: .sessionState,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "session_kept": EventPayload.field(sessionKept)
            ])
        )
    }

    public static func beginSignoutConfirmed(
        env: JourneyEnv
    ) -> StartedJourney<SignoutConfirmedStart> {
        let journey = Journey<SignoutConfirmedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .signoutConfirmed,
                correlationID: journey.correlationID
            )
        )
    }

    private static let signedOutScreenShownStepLimits: [String: Int] = [
        "clear_local_data_ms": 86_400_000,
        "route_to_sign_in_ms": 86_400_000,
    ]

    public static func endSignedOutScreenShown<Start: SignedOutScreenShownStarts>(
        journey: Journey<Start>,
        serverLogoutMs: Int?? = nil,
        clearLocalDataMs: Int?? = nil,
        routeToSignInMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .signedOutScreenShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "server_logout_ms": EventPayload.field(serverLogoutMs),
                "clear_local_data_ms": EventPayload.field(clearLocalDataMs),
                "route_to_sign_in_ms": EventPayload.field(routeToSignInMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.signedOutScreenShownStepLimits)
    }

    public static func endSignoutFinished<Start: SignoutFinishedStarts>(
        journey: Journey<Start>,
        signedOut: Bool?? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        return ClientEvent(
            type: .signoutFinished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "signed_out": EventPayload.field(signedOut)
            ])
        )
    }
}
