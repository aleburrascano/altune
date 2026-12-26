public enum EventPlayStartOutcome: String, EventValue, Sendable {
    case playing
    case neverStarted = "never_started"
}

public enum EventPlayStartTrigger: String, EventValue, Sendable {
    case play
    case queue
    case resume
    case remote
}

extension ClientEvent {
    public static func buildPlayStart(
        outcome: EventPlayStartOutcome?? = nil,
        trigger: EventPlayStartTrigger?? = nil,
        cold: Bool?? = nil,
        route: EventRouteID?? = nil,
        startMs: Int?? = nil,
        urlsMs: Int?? = nil,
        readyMs: Int?? = nil,
        progressMs: Int?? = nil,
        acquireMs: Int?? = nil,
        sinceLaunchMs: Int?? = nil,
        prefetched: Bool?? = nil,
        local: Bool?? = nil,
        cacheHit: Bool?? = nil,
        urlPrefetched: Bool?? = nil,
        acquired: Bool?? = nil,
        firstPlaySinceLaunch: Bool?? = nil,
        sessionRestoring: Bool?? = nil,
        setupNeeded: Bool?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .playStart,
            payload: EventPayload.object([
                "outcome": EventPayload.field(outcome),
                "trigger": EventPayload.field(trigger),
                "cold": EventPayload.field(cold),
                "route": EventPayload.field(route),
                "start_ms": EventPayload.field(startMs),
                "urls_ms": EventPayload.field(urlsMs),
                "ready_ms": EventPayload.field(readyMs),
                "progress_ms": EventPayload.field(progressMs),
                "acquire_ms": EventPayload.field(acquireMs),
                "since_launch_ms": EventPayload.field(sinceLaunchMs),
                "prefetched": EventPayload.field(prefetched),
                "local": EventPayload.field(local),
                "cache_hit": EventPayload.field(cacheHit),
                "url_prefetched": EventPayload.field(urlPrefetched),
                "acquired": EventPayload.field(acquired),
                "first_play_since_launch": EventPayload.field(firstPlaySinceLaunch),
                "session_restoring": EventPayload.field(sessionRestoring),
                "setup_needed": EventPayload.field(setupNeeded),
            ])
        )
    }

    public static func buildScrolledToEndOfPage(
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .scrolledToEndOfPage,
            searchID: searchID
        )
    }

    public static func buildActionPerformed(
        action: ActionName
    ) -> ClientEvent {
        ClientEvent(
            type: .actionPerformed,
            payload: EventPayload.object([
                "action": action.json
            ])
        )
    }
}
