public enum EventSessionEndedCrashKind: String, EventValue, Sendable {
    case native
    case jsFatal = "js_fatal"
    case errorBoundary = "error_boundary"
    case oom
}

public protocol SessionEndedStarts: JourneyStart {}

extension SessionStartedStart: SessionEndedStarts {}

public enum EventUserDayEndedCrashKind: String, EventValue, Sendable {
    case native
    case jsFatal = "js_fatal"
    case errorBoundary = "error_boundary"
    case oom
}

extension ClientEvent {
    public static func buildSessionEnded(
        crashed: Bool?? = nil,
        crashKind: EventSessionEndedCrashKind?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .sessionEnded,
            payload: EventPayload.object([
                "crashed": EventPayload.field(crashed),
                "crash_kind": EventPayload.field(crashKind),
            ])
        )
    }

    public static func endSessionEnded<Start: SessionEndedStarts>(
        journey: Journey<Start>,
        crashed: Bool?? = nil,
        crashKind: EventSessionEndedCrashKind?? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        return ClientEvent(
            type: .sessionEnded,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "crashed": EventPayload.field(crashed),
                "crash_kind": EventPayload.field(crashKind),
            ])
        )
    }

    public static func buildUserDayEnded(
        crashed: Bool?? = nil,
        crashKind: EventUserDayEndedCrashKind?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .userDayEnded,
            payload: EventPayload.object([
                "crashed": EventPayload.field(crashed),
                "crash_kind": EventPayload.field(crashKind),
            ])
        )
    }
}
