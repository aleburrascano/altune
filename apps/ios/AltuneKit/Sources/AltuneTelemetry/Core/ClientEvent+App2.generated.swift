public protocol ScreenContentVisibleStarts: JourneyStart {}

extension NavTappedStart: ScreenContentVisibleStarts {}

public enum TapReceivedStart: JourneyStart {
    public typealias Step = TapReceivedStep
    public static let eventType = EventType.tapReceived
}

public enum TapReceivedStep: String, Sendable {
    case handlerTimeMs = "handler_time_ms"
    case inputDelayMs = "input_delay_ms"
    case nextPaintMs = "next_paint_ms"
    case presentationDelayMs = "presentation_delay_ms"
}

public protocol NextFramePaintedStarts: JourneyStart {}

extension TapReceivedStart: NextFramePaintedStarts {}

public enum SessionStartedStart: JourneyStart {
    public static let eventType = EventType.sessionStarted
}

extension ClientEvent {
    public static func buildScreenContentVisible(
        tapToHighlightMs: Int?? = nil,
        routeChangeMs: Int?? = nil,
        firstPaintMs: Int?? = nil,
        dataReadyMs: Int?? = nil,
        cacheHit: Bool?? = nil,
        scrollRestored: Bool?? = nil,
        backgroundRefetchMs: Int?? = nil,
        duplicateRequests: Int?? = nil,
        duplicateRoute: EventRouteID?? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .screenContentVisible,
            payload: EventPayload.object([
                "tap_to_highlight_ms": EventPayload.field(tapToHighlightMs),
                "route_change_ms": EventPayload.field(routeChangeMs),
                "first_paint_ms": EventPayload.field(firstPaintMs),
                "data_ready_ms": EventPayload.field(dataReadyMs),
                "cache_hit": EventPayload.field(cacheHit),
                "scroll_restored": EventPayload.field(scrollRestored),
                "background_refetch_ms": EventPayload.field(backgroundRefetchMs),
                "duplicate_requests": EventPayload.field(duplicateRequests),
                "duplicate_route": EventPayload.field(duplicateRoute),
            ])
        )
    }

    private static let screenContentVisibleStepLimits: [String: Int] = [
        "tap_to_highlight_ms": 86_400_000,
        "route_change_ms": 86_400_000,
        "first_paint_ms": 86_400_000,
        "data_ready_ms": 86_400_000,
        "background_refetch_ms": 86_400_000,
    ]

    public static func endScreenContentVisible<Start: ScreenContentVisibleStarts>(
        journey: Journey<Start>,
        tapToHighlightMs: Int?? = nil,
        routeChangeMs: Int?? = nil,
        firstPaintMs: Int?? = nil,
        dataReadyMs: Int?? = nil,
        cacheHit: Bool?? = nil,
        scrollRestored: Bool?? = nil,
        backgroundRefetchMs: Int?? = nil,
        duplicateRequests: Int?? = nil,
        duplicateRoute: EventRouteID?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .screenContentVisible,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "tap_to_highlight_ms": EventPayload.field(tapToHighlightMs),
                "route_change_ms": EventPayload.field(routeChangeMs),
                "first_paint_ms": EventPayload.field(firstPaintMs),
                "data_ready_ms": EventPayload.field(dataReadyMs),
                "cache_hit": EventPayload.field(cacheHit),
                "scroll_restored": EventPayload.field(scrollRestored),
                "background_refetch_ms": EventPayload.field(backgroundRefetchMs),
                "duplicate_requests": EventPayload.field(duplicateRequests),
                "duplicate_route": EventPayload.field(duplicateRoute),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.screenContentVisibleStepLimits)
    }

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

    private static let nextFramePaintedStepLimits: [String: Int] = [
        "next_paint_ms": 86_400_000,
        "input_delay_ms": 86_400_000,
        "handler_time_ms": 86_400_000,
        "presentation_delay_ms": 86_400_000,
    ]

    public static func endNextFramePainted<Start: NextFramePaintedStarts>(
        journey: Journey<Start>,
        nextPaintMs: Int?? = nil,
        inputDelayMs: Int?? = nil,
        handlerTimeMs: Int?? = nil,
        presentationDelayMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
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
        return journey.withSteps(event, limits: Self.nextFramePaintedStepLimits)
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
}
