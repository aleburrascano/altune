public enum EventServerStateChangedSource: String, EventValue, Sendable {
    case sse
    case poll
    case response
}

public enum ServerStateChangedStart: JourneyStart {
    public static let eventType = EventType.serverStateChanged
}

public protocol StatusShownStarts: JourneyStart {}

extension ServerStateChangedStart: StatusShownStarts {}

extension ClientEvent {
    public static func beginServerStateChanged(
        env: JourneyEnv,
        source: EventServerStateChangedSource?? = nil,
        lagMs: Int?? = nil
    ) -> StartedJourney<ServerStateChangedStart> {
        let journey = Journey<ServerStateChangedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .serverStateChanged,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "source": EventPayload.field(source),
                    "lag_ms": EventPayload.field(lagMs),
                ])
            )
        )
    }

    public static func endStatusShown<Start: StatusShownStarts>(
        journey: Journey<Start>,
        shownMatchesServer: Bool?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .statusShown,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "shown_matches_server": EventPayload.field(shownMatchesServer),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildWrongTrackWindowClosed(
        elapsedMs: Int?? = nil,
        wrongTrackReported: Bool?? = nil,
        playedMs: Int?? = nil,
        reportedByTrack: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .wrongTrackWindowClosed,
            payload: EventPayload.object([
                "elapsed_ms": EventPayload.field(elapsedMs),
                "wrong_track_reported": EventPayload.field(wrongTrackReported),
                "played_ms": EventPayload.field(playedMs),
                "reported_by_track": EventPayload.field(reportedByTrack),
            ])
        )
    }
}
