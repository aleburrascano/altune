public enum TrackEndedStart: JourneyStart {
    public typealias Step = TrackEndedStep
    public static let eventType = EventType.trackEnded
}

public enum TrackEndedStep: String, Sendable {
    case decodeToAudibleMs = "decode_to_audible_ms"
    case fileOpenMs = "file_open_ms"
    case firstByteToAudibleMs = "first_byte_to_audible_ms"
    case indexLookupMs = "index_lookup_ms"
    case tapToRequestMs = "tap_to_request_ms"
}

public protocol QueueRestoredStarts: JourneyStart {}

extension AppOpenedStart: QueueRestoredStarts {}

extension ClientEvent {
    public static func beginTrackEnded(
        env: JourneyEnv
    ) -> StartedJourney<TrackEndedStart> {
        let journey = Journey<TrackEndedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .trackEnded,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildQueueRestored(
        sameTrack: Bool?? = nil,
        positionMs: Int?? = nil,
        fetchSavedQueueMs: Int?? = nil,
        loadTracksMs: Int?? = nil,
        seekToPositionMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .queueRestored,
            payload: EventPayload.object([
                "same_track": EventPayload.field(sameTrack),
                "position_ms": EventPayload.field(positionMs),
                "fetch_saved_queue_ms": EventPayload.field(fetchSavedQueueMs),
                "load_tracks_ms": EventPayload.field(loadTracksMs),
                "seek_to_position_ms": EventPayload.field(seekToPositionMs),
            ])
        )
    }

    private static let queueRestoredStepLimits: [String: Int] = [
        "position_ms": 86_400_000,
        "fetch_saved_queue_ms": 86_400_000,
        "load_tracks_ms": 86_400_000,
        "seek_to_position_ms": 86_400_000,
    ]

    public static func endQueueRestored<Start: QueueRestoredStarts>(
        journey: Journey<Start>,
        sameTrack: Bool?? = nil,
        positionMs: Int?? = nil,
        fetchSavedQueueMs: Int?? = nil,
        loadTracksMs: Int?? = nil,
        seekToPositionMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .queueRestored,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "same_track": EventPayload.field(sameTrack),
                "position_ms": EventPayload.field(positionMs),
                "fetch_saved_queue_ms": EventPayload.field(fetchSavedQueueMs),
                "load_tracks_ms": EventPayload.field(loadTracksMs),
                "seek_to_position_ms": EventPayload.field(seekToPositionMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.queueRestoredStepLimits)
    }
}
