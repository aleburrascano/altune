public enum MailRequestSentStart: JourneyStart {
    public static let eventType = EventType.mailRequestSent
}

public protocol MailHandoffReportedStarts: JourneyStart {}

extension MailRequestSentStart: MailHandoffReportedStarts {}

public enum RecoverSubmittedStart: JourneyStart {
    public static let eventType = EventType.recoverSubmitted
}

public protocol CheckEmailNoticeShownStarts: JourneyStart {}

extension RecoverSubmittedStart: CheckEmailNoticeShownStarts {}

public enum AuthLinkOpenedStart: JourneyStart {
    public static let eventType = EventType.authLinkOpened
}

public enum EventLinkOutcomeShownOutcome: String, EventValue, Sendable {
    case signedIn = "signed_in"
    case resetForm = "reset_form"
    case failed
}

public protocol LinkOutcomeShownStarts: JourneyStart {}

extension AuthLinkOpenedStart: LinkOutcomeShownStarts {}

public enum PasswordSubmittedStart: JourneyStart {
    public static let eventType = EventType.passwordSubmitted
}

public enum PasswordUpdatedStart: JourneyStart {
    public static let eventType = EventType.passwordUpdated
}

extension ClientEvent {
    public static func beginMailRequestSent(
        env: JourneyEnv
    ) -> StartedJourney<MailRequestSentStart> {
        let journey = Journey<MailRequestSentStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .mailRequestSent,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildMailHandoffReported(
        accepted: Bool?? = nil,
        queueWaitMs: Int?? = nil,
        smtpConnectMs: Int?? = nil,
        smtpAcceptMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .mailHandoffReported,
            payload: EventPayload.object([
                "accepted": EventPayload.field(accepted),
                "queue_wait_ms": EventPayload.field(queueWaitMs),
                "smtp_connect_ms": EventPayload.field(smtpConnectMs),
                "smtp_accept_ms": EventPayload.field(smtpAcceptMs),
            ])
        )
    }

    public static func endMailHandoffReported<Start: MailHandoffReportedStarts>(
        journey: Journey<Start>,
        accepted: Bool?? = nil,
        queueWaitMs: Int?? = nil,
        smtpConnectMs: Int?? = nil,
        smtpAcceptMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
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

    public static func buildCheckEmailNoticeShown(
        validateFormMs: Int?? = nil,
        recoverRequestMs: Int?? = nil,
        serverAnswerMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .checkEmailNoticeShown,
            payload: EventPayload.object([
                "validate_form_ms": EventPayload.field(validateFormMs),
                "recover_request_ms": EventPayload.field(recoverRequestMs),
                "server_answer_ms": EventPayload.field(serverAnswerMs),
            ])
        )
    }

    public static func endCheckEmailNoticeShown<Start: CheckEmailNoticeShownStarts>(
        journey: Journey<Start>,
        validateFormMs: Int?? = nil,
        recoverRequestMs: Int?? = nil,
        serverAnswerMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .checkEmailNoticeShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "validate_form_ms": EventPayload.field(validateFormMs),
                "recover_request_ms": EventPayload.field(recoverRequestMs),
                "server_answer_ms": EventPayload.field(serverAnswerMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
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

    public static func buildLinkOutcomeShown(
        outcome: EventLinkOutcomeShownOutcome?? = nil,
        signedInAfter: Bool?? = nil,
        failureShown: Bool?? = nil,
        parseLinkMs: Int?? = nil,
        verifyRequestMs: Int?? = nil,
        serverVerifyMs: Int?? = nil,
        persistSessionMs: Int?? = nil,
        routeMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .linkOutcomeShown,
            payload: EventPayload.object([
                "outcome": EventPayload.field(outcome),
                "signed_in_after": EventPayload.field(signedInAfter),
                "failure_shown": EventPayload.field(failureShown),
                "parse_link_ms": EventPayload.field(parseLinkMs),
                "verify_request_ms": EventPayload.field(verifyRequestMs),
                "server_verify_ms": EventPayload.field(serverVerifyMs),
                "persist_session_ms": EventPayload.field(persistSessionMs),
                "route_ms": EventPayload.field(routeMs),
            ])
        )
    }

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
        return ClientEvent(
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
}
