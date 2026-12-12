public protocol SignupResultStarts: JourneyStart {}

extension SignupSubmittedStart: SignupResultStarts {}

public enum MailRequestSentStart: JourneyStart {
    public typealias Step = MailRequestSentStep
    public static let eventType = EventType.mailRequestSent
}

public enum MailRequestSentStep: String, Sendable {
    case queueWaitMs = "queue_wait_ms"
    case smtpAcceptMs = "smtp_accept_ms"
    case smtpConnectMs = "smtp_connect_ms"
}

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

extension ClientEvent {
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

    private static let signupResultStepLimits: [String: Int] = [
        "validate_form_ms": 86_400_000,
        "signup_request_ms": 86_400_000,
        "mail_handoff_ms": 86_400_000,
    ]

    public static func endSignupResult<Start: SignupResultStarts>(
        journey: Journey<Start>,
        validateFormMs: Int?? = nil,
        signupRequestMs: Int?? = nil,
        serverCreateUserMs: Int?? = nil,
        mailHandoffMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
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
        return journey.withSteps(event, limits: Self.signupResultStepLimits)
    }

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
}
