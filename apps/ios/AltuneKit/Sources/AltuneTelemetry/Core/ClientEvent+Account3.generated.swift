public protocol OthersRevokeFinishedStarts: JourneyStart {}

extension PasswordUpdatedStart: OthersRevokeFinishedStarts {}

public enum EventAppOpenedChangeEvent: String, EventValue, Sendable {
    case appUpdate = "app_update"
    case osUpdate = "os_update"
    case deviceRestart = "device_restart"
    case lowStorageCleanup = "low_storage_cleanup"
}

public enum AppOpenedStart: JourneyStart {
    public static let eventType = EventType.appOpened
}

public protocol SessionResolvedStarts: JourneyStart {}

extension AppOpenedStart: SessionResolvedStarts {}

public enum RefreshStartedStart: JourneyStart {
    public static let eventType = EventType.refreshStarted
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
    public static let eventType = EventType.signoutConfirmed
}

extension ClientEvent {
    public static func buildOthersRevokeFinished(
        othersRevoked: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .othersRevokeFinished,
            payload: EventPayload.object([
                "others_revoked": EventPayload.field(othersRevoked)
            ])
        )
    }

    public static func endOthersRevokeFinished<Start: OthersRevokeFinishedStarts>(
        journey: Journey<Start>,
        othersRevoked: Bool?? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        return ClientEvent(
            type: .othersRevokeFinished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "others_revoked": EventPayload.field(othersRevoked)
            ])
        )
    }

    public static func beginAppOpened(
        env: JourneyEnv,
        afterChange: Bool?? = nil,
        changeEvent: EventAppOpenedChangeEvent?? = nil
    ) -> StartedJourney<AppOpenedStart> {
        let journey = Journey<AppOpenedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .appOpened,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "after_change": EventPayload.field(afterChange),
                    "change_event": EventPayload.field(changeEvent),
                ])
            )
        )
    }

    public static func buildSessionResolved(
        signedIn: Bool?? = nil,
        readStoredSessionMs: Int?? = nil,
        tokenStillFreshMs: Int?? = nil,
        refreshRequestMs: Int?? = nil,
        persistSessionMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .sessionResolved,
            payload: EventPayload.object([
                "signed_in": EventPayload.field(signedIn),
                "read_stored_session_ms": EventPayload.field(readStoredSessionMs),
                "token_still_fresh_ms": EventPayload.field(tokenStillFreshMs),
                "refresh_request_ms": EventPayload.field(refreshRequestMs),
                "persist_session_ms": EventPayload.field(persistSessionMs),
            ])
        )
    }

    public static func endSessionResolved<Start: SessionResolvedStarts>(
        journey: Journey<Start>,
        signedIn: Bool?? = nil,
        readStoredSessionMs: Int?? = nil,
        tokenStillFreshMs: Int?? = nil,
        refreshRequestMs: Int?? = nil,
        persistSessionMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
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

    public static func buildRefreshDone(
        refreshRequestMs: Int?? = nil,
        serverRotateTokenMs: Int?? = nil,
        persistSessionMs: Int?? = nil,
        refreshesPerHour: Int?? = nil,
        trigger: EventRefreshDoneTrigger?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .refreshDone,
            payload: EventPayload.object([
                "refresh_request_ms": EventPayload.field(refreshRequestMs),
                "server_rotate_token_ms": EventPayload.field(serverRotateTokenMs),
                "persist_session_ms": EventPayload.field(persistSessionMs),
                "refreshes_per_hour": EventPayload.field(refreshesPerHour),
                "trigger": EventPayload.field(trigger),
            ])
        )
    }

    public static func endRefreshDone<Start: RefreshDoneStarts>(
        journey: Journey<Start>,
        refreshRequestMs: Int?? = nil,
        serverRotateTokenMs: Int?? = nil,
        persistSessionMs: Int?? = nil,
        refreshesPerHour: Int?? = nil,
        trigger: EventRefreshDoneTrigger?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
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

    public static func buildSessionState(
        sessionKept: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .sessionState,
            payload: EventPayload.object([
                "session_kept": EventPayload.field(sessionKept)
            ])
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
}
