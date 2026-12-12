public protocol RemoveFinishedStarts: JourneyStart {}

extension RemoveRequestedStart: RemoveFinishedStarts {}

extension ClientEvent {
    private static let removeFinishedStepLimits: [String: Int] = ["run_ms": 86_400_000]

    public static func endRemoveFinished<Start: RemoveFinishedStarts>(
        journey: Journey<Start>,
        requested: Int?? = nil,
        removed: Int?? = nil,
        leftBehind: Int?? = nil,
        runMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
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
        return journey.withSteps(event, limits: Self.removeFinishedStepLimits)
    }
}
