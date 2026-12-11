public enum StorageShownStart: JourneyStart {
    public static let eventType = EventType.storageShown
}

public enum RemoveRequestedStart: JourneyStart {
    public static let eventType = EventType.removeRequested
}

public protocol RemoveFinishedStarts: JourneyStart {}

extension RemoveRequestedStart: RemoveFinishedStarts {}

extension ClientEvent {
    public static func beginStorageShown(
        env: JourneyEnv
    ) -> StartedJourney<StorageShownStart> {
        let journey = Journey<StorageShownStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .storageShown,
                correlationID: journey.correlationID
            )
        )
    }

    public static func beginRemoveRequested(
        env: JourneyEnv
    ) -> StartedJourney<RemoveRequestedStart> {
        let journey = Journey<RemoveRequestedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .removeRequested,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildRemoveFinished(
        requested: Int?? = nil,
        removed: Int?? = nil,
        leftBehind: Int?? = nil,
        runMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .removeFinished,
            payload: EventPayload.object([
                "requested": EventPayload.field(requested),
                "removed": EventPayload.field(removed),
                "left_behind": EventPayload.field(leftBehind),
                "run_ms": EventPayload.field(runMs),
            ])
        )
    }

    public static func endRemoveFinished<Start: RemoveFinishedStarts>(
        journey: Journey<Start>,
        requested: Int?? = nil,
        removed: Int?? = nil,
        leftBehind: Int?? = nil,
        runMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .removeFinished,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "requested": EventPayload.field(requested),
                "removed": EventPayload.field(removed),
                "left_behind": EventPayload.field(leftBehind),
                "run_ms": EventPayload.field(runMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }
}
