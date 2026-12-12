public protocol SignedOutScreenShownStarts: JourneyStart {}

extension SignoutConfirmedStart: SignedOutScreenShownStarts {}

public protocol SignoutFinishedStarts: JourneyStart {}

extension SignoutConfirmedStart: SignoutFinishedStarts {}

extension ClientEvent {
    public static func buildSignedOutScreenShown(
        serverLogoutMs: Int?? = nil,
        clearLocalDataMs: Int?? = nil,
        routeToSignInMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .signedOutScreenShown,
            payload: EventPayload.object([
                "server_logout_ms": EventPayload.field(serverLogoutMs),
                "clear_local_data_ms": EventPayload.field(clearLocalDataMs),
                "route_to_sign_in_ms": EventPayload.field(routeToSignInMs),
            ])
        )
    }

    public static func endSignedOutScreenShown<Start: SignedOutScreenShownStarts>(
        journey: Journey<Start>,
        serverLogoutMs: Int?? = nil,
        clearLocalDataMs: Int?? = nil,
        routeToSignInMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .signedOutScreenShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "server_logout_ms": EventPayload.field(serverLogoutMs),
                "clear_local_data_ms": EventPayload.field(clearLocalDataMs),
                "route_to_sign_in_ms": EventPayload.field(routeToSignInMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildSignoutFinished(
        signedOut: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .signoutFinished,
            payload: EventPayload.object([
                "signed_out": EventPayload.field(signedOut)
            ])
        )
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
