public enum TapReceivedStart: JourneyStart {
    public static let eventType = EventType.tapReceived
}

public protocol NextFramePaintedStarts: JourneyStart {}

extension TapReceivedStart: NextFramePaintedStarts {}

public enum SessionStartedStart: JourneyStart {
    public static let eventType = EventType.sessionStarted
}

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
    public static func beginTapReceived(
        env: JourneyEnv
    ) -> StartedJourney<TapReceivedStart> {
        let journey = Journey<TapReceivedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .tapReceived,
                correlationID: journey.correlationID
            )
        )
    }

    public static func buildNextFramePainted(
        nextPaintMs: Int?? = nil,
        inputDelayMs: Int?? = nil,
        handlerTimeMs: Int?? = nil,
        presentationDelayMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .nextFramePainted,
            payload: EventPayload.object([
                "next_paint_ms": EventPayload.field(nextPaintMs),
                "input_delay_ms": EventPayload.field(inputDelayMs),
                "handler_time_ms": EventPayload.field(handlerTimeMs),
                "presentation_delay_ms": EventPayload.field(presentationDelayMs),
            ])
        )
    }

    public static func endNextFramePainted<Start: NextFramePaintedStarts>(
        journey: Journey<Start>,
        nextPaintMs: Int?? = nil,
        inputDelayMs: Int?? = nil,
        handlerTimeMs: Int?? = nil,
        presentationDelayMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .nextFramePainted,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "next_paint_ms": EventPayload.field(nextPaintMs),
                "input_delay_ms": EventPayload.field(inputDelayMs),
                "handler_time_ms": EventPayload.field(handlerTimeMs),
                "presentation_delay_ms": EventPayload.field(presentationDelayMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildPageHidden(
        elapsedMs: Int?? = nil,
        interacted: Bool?? = nil,
        inpMs: Int?? = nil,
        inputDelayMs: Int?? = nil,
        processingDurationMs: Int?? = nil,
        presentationDelayMs: Int?? = nil,
        longAnimationFrameScriptMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .pageHidden,
            payload: EventPayload.object([
                "elapsed_ms": EventPayload.field(elapsedMs),
                "interacted": EventPayload.field(interacted),
                "inp_ms": EventPayload.field(inpMs),
                "input_delay_ms": EventPayload.field(inputDelayMs),
                "processing_duration_ms": EventPayload.field(processingDurationMs),
                "presentation_delay_ms": EventPayload.field(presentationDelayMs),
                "long_animation_frame_script_ms": EventPayload.field(longAnimationFrameScriptMs),
            ])
        )
    }

    public static func buildForegroundHourCounted(
        maxHangMs: Int?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .foregroundHourCounted,
            payload: EventPayload.object([
                "max_hang_ms": EventPayload.field(maxHangMs)
            ])
        )
    }

    public static func buildAnimationSampled(
        hitchMsPerSecond: Double?? = nil,
        commitHitchMs: Int?? = nil,
        renderHitchMs: Int?? = nil,
        route: EventRouteID?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .animationSampled,
            payload: EventPayload.object([
                "hitch_ms_per_second": EventPayload.field(hitchMsPerSecond),
                "commit_hitch_ms": EventPayload.field(commitHitchMs),
                "render_hitch_ms": EventPayload.field(renderHitchMs),
                "route": EventPayload.field(route),
            ])
        )
    }

    public static func beginSessionStarted(
        env: JourneyEnv
    ) -> StartedJourney<SessionStartedStart> {
        let journey = Journey<SessionStartedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .sessionStarted,
                correlationID: journey.correlationID
            )
        )
    }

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
