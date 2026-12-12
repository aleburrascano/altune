public enum EventIdleMinuteCountedPollSource: String, EventValue, Sendable {
    case timer
    case eventStream = "event_stream"
    case focus
}

extension ClientEvent {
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
