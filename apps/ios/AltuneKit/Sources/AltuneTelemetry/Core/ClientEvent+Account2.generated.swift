public protocol MailHandoffReportedStarts: JourneyStart {}

extension MailRequestSentStart: MailHandoffReportedStarts {}

public enum RecoverSubmittedStart: JourneyStart {
    public typealias Step = RecoverSubmittedStep
    public static let eventType = EventType.recoverSubmitted
}

public enum RecoverSubmittedStep: String, Sendable {
    case recoverRequestMs = "recover_request_ms"
    case validateFormMs = "validate_form_ms"
}

public protocol CheckEmailNoticeShownStarts: JourneyStart {}

extension RecoverSubmittedStart: CheckEmailNoticeShownStarts {}

public enum AuthLinkOpenedStart: JourneyStart {
    public typealias Step = AuthLinkOpenedStep
    public static let eventType = EventType.authLinkOpened
}

public enum AuthLinkOpenedStep: String, Sendable {
    case parseLinkMs = "parse_link_ms"
    case persistSessionMs = "persist_session_ms"
    case routeMs = "route_ms"
    case verifyRequestMs = "verify_request_ms"
}

public enum EventLinkOutcomeShownOutcome: String, EventValue, Sendable {
    case signedIn = "signed_in"
    case resetForm = "reset_form"
    case failed
}

public protocol LinkOutcomeShownStarts: JourneyStart {}

extension AuthLinkOpenedStart: LinkOutcomeShownStarts {}

public enum PasswordSubmittedStart: JourneyStart {
    public typealias Step = PasswordSubmittedStep
    public static let eventType = EventType.passwordSubmitted
}

public enum PasswordSubmittedStep: String, Sendable {
    case codeExchangeRequestMs = "code_exchange_request_ms"
    case parseLinkMs = "parse_link_ms"
    case parseRedirectMs = "parse_redirect_ms"
    case persistSessionMs = "persist_session_ms"
    case routeMs = "route_ms"
    case routeToLibraryMs = "route_to_library_ms"
    case tokenRequestMs = "token_request_ms"
    case updateRequestMs = "update_request_ms"
    case validateFormMs = "validate_form_ms"
    case verifyRequestMs = "verify_request_ms"
}

public enum PasswordUpdatedStart: JourneyStart {
    public static let eventType = EventType.passwordUpdated
}

public protocol OthersRevokeFinishedStarts: JourneyStart {}

extension PasswordUpdatedStart: OthersRevokeFinishedStarts {}

public enum EventAppOpenedChangeEvent: String, EventValue, Sendable {
    case appUpdate = "app_update"
    case osUpdate = "os_update"
    case deviceRestart = "device_restart"
    case lowStorageCleanup = "low_storage_cleanup"
}

public enum AppOpenedStart: JourneyStart {
    public typealias Step = AppOpenedStep
    public static let eventType = EventType.appOpened
}

public enum AppOpenedStep: String, Sendable {
    case ageMs = "age_ms"
    case fetchSavedQueueMs = "fetch_saved_queue_ms"
    case fileCheckMs = "file_check_ms"
    case indexLoadMs = "index_load_ms"
    case loadTracksMs = "load_tracks_ms"
    case persistSessionMs = "persist_session_ms"
    case positionMs = "position_ms"
    case readStoredSessionMs = "read_stored_session_ms"
    case refreshRequestMs = "refresh_request_ms"
    case renderMs = "render_ms"
    case seekToPositionMs = "seek_to_position_ms"
    case tokenStillFreshMs = "token_still_fresh_ms"
}

extension ClientEvent {
    private static let mailHandoffReportedStepLimits: [String: Int] = [
        "queue_wait_ms": 86_400_000,
        "smtp_connect_ms": 86_400_000,
        "smtp_accept_ms": 86_400_000,
    ]

    public static func endMailHandoffReported<Start: MailHandoffReportedStarts>(
        journey: Journey<Start>,
        accepted: Bool?? = nil,
        queueWaitMs: Int?? = nil,
        smtpConnectMs: Int?? = nil,
        smtpAcceptMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .mailHandoffReported,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "accepted": EventPayload.field(accepted),
                "queue_wait_ms": EventPayload.field(queueWaitMs),
                "smtp_connect_ms": EventPayload.field(smtpConnectMs),
                "smtp_accept_ms": EventPayload.field(smtpAcceptMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.mailHandoffReportedStepLimits)
    }

    public static func beginRecoverSubmitted(
        env: JourneyEnv
    ) -> StartedJourney<RecoverSubmittedStart> {
        let journey = Journey<RecoverSubmittedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .recoverSubmitted,
                correlationID: journey.correlationID
            )
        )
    }

    private static let checkEmailNoticeShownStepLimits: [String: Int] = [
        "validate_form_ms": 86_400_000,
        "recover_request_ms": 86_400_000,
    ]

    public static func endCheckEmailNoticeShown<Start: CheckEmailNoticeShownStarts>(
        journey: Journey<Start>,
        validateFormMs: Int?? = nil,
        recoverRequestMs: Int?? = nil,
        serverAnswerMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .checkEmailNoticeShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "validate_form_ms": EventPayload.field(validateFormMs),
                "recover_request_ms": EventPayload.field(recoverRequestMs),
                "server_answer_ms": EventPayload.field(serverAnswerMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.checkEmailNoticeShownStepLimits)
    }

    public static func beginAuthLinkOpened(
        env: JourneyEnv
    ) -> StartedJourney<AuthLinkOpenedStart> {
        let journey = Journey<AuthLinkOpenedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .authLinkOpened,
                correlationID: journey.correlationID
            )
        )
    }

    private static let linkOutcomeShownStepLimits: [String: Int] = [
        "parse_link_ms": 86_400_000,
        "verify_request_ms": 86_400_000,
        "persist_session_ms": 86_400_000,
        "route_ms": 86_400_000,
    ]

    public static func endLinkOutcomeShown<Start: LinkOutcomeShownStarts>(
        journey: Journey<Start>,
        outcome: EventLinkOutcomeShownOutcome?? = nil,
        signedInAfter: Bool?? = nil,
        failureShown: Bool?? = nil,
        parseLinkMs: Int?? = nil,
        verifyRequestMs: Int?? = nil,
        serverVerifyMs: Int?? = nil,
        persistSessionMs: Int?? = nil,
        routeMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .linkOutcomeShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "outcome": EventPayload.field(outcome),
                "signed_in_after": EventPayload.field(signedInAfter),
                "failure_shown": EventPayload.field(failureShown),
                "parse_link_ms": EventPayload.field(parseLinkMs),
                "verify_request_ms": EventPayload.field(verifyRequestMs),
                "server_verify_ms": EventPayload.field(serverVerifyMs),
                "persist_session_ms": EventPayload.field(persistSessionMs),
                "route_ms": EventPayload.field(routeMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.linkOutcomeShownStepLimits)
    }

    public static func beginPasswordSubmitted(
        env: JourneyEnv
    ) -> StartedJourney<PasswordSubmittedStart> {
        let journey = Journey<PasswordSubmittedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .passwordSubmitted,
                correlationID: journey.correlationID
            )
        )
    }

    public static func beginPasswordUpdated(
        env: JourneyEnv
    ) -> StartedJourney<PasswordUpdatedStart> {
        let journey = Journey<PasswordUpdatedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .passwordUpdated,
                correlationID: journey.correlationID
            )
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
}
