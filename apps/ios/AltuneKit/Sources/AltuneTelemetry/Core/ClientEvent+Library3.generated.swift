public enum GroupOpenedStart: JourneyStart {
    public static let eventType = EventType.groupOpened
}

public enum EventGroupSessionEndedGroupKind: String, EventValue, Sendable {
    case album
    case artist
}

public enum EventGroupSessionEndedFixKind: String, EventValue, Sendable {
    case noneValue = "none"
    case rename
    case regroup
    case merge
    case other
}

public protocol GroupSessionEndedStarts: JourneyStart {}

extension GroupOpenedStart: GroupSessionEndedStarts {}

public enum EventIdleMinuteCountedPollSource: String, EventValue, Sendable {
    case timer
    case eventStream = "event_stream"
    case focus
}

extension ClientEvent {
    public static func beginGroupOpened(
        env: JourneyEnv
    ) -> StartedJourney<GroupOpenedStart> {
        let journey = Journey<GroupOpenedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .groupOpened,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildGroupSessionEnded(
        fixedByHand: Bool?? = nil,
        groupKind: EventGroupSessionEndedGroupKind?? = nil,
        fixKind: EventGroupSessionEndedFixKind?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .groupSessionEnded,
            payload: EventPayload.object([
                "fixed_by_hand": EventPayload.field(fixedByHand),
                "group_kind": EventPayload.field(groupKind),
                "fix_kind": EventPayload.field(fixKind),
            ])
        )
    }

    public static func endGroupSessionEnded<Start: GroupSessionEndedStarts>(
        journey: Journey<Start>,
        fixedByHand: Bool?? = nil,
        groupKind: EventGroupSessionEndedGroupKind?? = nil,
        fixKind: EventGroupSessionEndedFixKind?? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        return ClientEvent(
            type: .groupSessionEnded,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "fixed_by_hand": EventPayload.field(fixedByHand),
                "group_kind": EventPayload.field(groupKind),
                "fix_kind": EventPayload.field(fixKind),
            ])
        )
    }

    public static func buildIdleMinuteCounted(
        requests: Int?? = nil,
        pollSource: EventIdleMinuteCountedPollSource?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .idleMinuteCounted,
            payload: EventPayload.object([
                "requests": EventPayload.field(requests),
                "poll_source": EventPayload.field(pollSource),
            ])
        )
    }
}
