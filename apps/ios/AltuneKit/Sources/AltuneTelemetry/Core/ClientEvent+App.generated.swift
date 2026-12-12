public enum ProcessStartedStart: JourneyStart {
    public typealias Step = ProcessStartedStep
    public static let eventType = EventType.processStarted
}

public enum ProcessStartedStep: String, Sendable {
    case cachedLibraryReadMs = "cached_library_read_ms"
    case firstContentMs = "first_content_ms"
    case firstFrameMs = "first_frame_ms"
    case firstRenderMs = "first_render_ms"
    case fontsAndAssetsMs = "fonts_and_assets_ms"
    case processToJsReadyMs = "process_to_js_ready_ms"
    case repaintMs = "repaint_ms"
    case sessionReadFromStorageMs = "session_read_from_storage_ms"
    case sessionReadMs = "session_read_ms"
    case staleDataRefetchMs = "stale_data_refetch_ms"
    case systemSetupMs = "system_setup_ms"
    case tokenCheckMs = "token_check_ms"
}

public protocol AppUsableStarts: JourneyStart {}

extension AppBackgroundedStart: AppUsableStarts {}
extension AppForegroundedStart: AppUsableStarts {}
extension ProcessStartedStart: AppUsableStarts {}

public protocol FirstFrameStarts: JourneyStart {}

extension ProcessStartedStart: FirstFrameStarts {}

public enum AppForegroundedStart: JourneyStart {
    public typealias Step = AppForegroundedStep
    public static let eventType = EventType.appForegrounded
}

public enum AppForegroundedStep: String, Sendable {
    case cachedLibraryReadMs = "cached_library_read_ms"
    case firstContentMs = "first_content_ms"
    case firstFrameMs = "first_frame_ms"
    case fontsAndAssetsMs = "fonts_and_assets_ms"
    case processToJsReadyMs = "process_to_js_ready_ms"
    case repaintMs = "repaint_ms"
    case sessionReadFromStorageMs = "session_read_from_storage_ms"
    case sessionReadMs = "session_read_ms"
    case staleDataRefetchMs = "stale_data_refetch_ms"
    case tokenCheckMs = "token_check_ms"
}

public enum AppBackgroundedStart: JourneyStart {
    public typealias Step = AppBackgroundedStep
    public static let eventType = EventType.appBackgrounded
}

public enum AppBackgroundedStep: String, Sendable {
    case cachedLibraryReadMs = "cached_library_read_ms"
    case firstContentMs = "first_content_ms"
    case firstFrameMs = "first_frame_ms"
    case fontsAndAssetsMs = "fonts_and_assets_ms"
    case processToJsReadyMs = "process_to_js_ready_ms"
    case repaintMs = "repaint_ms"
    case sessionReadFromStorageMs = "session_read_from_storage_ms"
    case sessionReadMs = "session_read_ms"
    case staleDataRefetchMs = "stale_data_refetch_ms"
    case tokenCheckMs = "token_check_ms"
}

public enum NavTappedStart: JourneyStart {
    public typealias Step = NavTappedStep
    public static let eventType = EventType.navTapped
}

public enum NavTappedStep: String, Sendable {
    case backgroundRefetchMs = "background_refetch_ms"
    case dataReadyMs = "data_ready_ms"
    case firstPaintMs = "first_paint_ms"
    case routeChangeMs = "route_change_ms"
    case tapToHighlightMs = "tap_to_highlight_ms"
}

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

extension ClientEvent {
    public static func beginProcessStarted(
        env: JourneyEnv,
        offline: Bool?? = nil,
        firstLaunchOfUpdate: Bool?? = nil
    ) -> StartedJourney<ProcessStartedStart> {
        let journey = Journey<ProcessStartedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .processStarted,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "offline": EventPayload.field(offline),
                    "first_launch_of_update": EventPayload.field(firstLaunchOfUpdate),
                ])
            )
        )
    }

    private static let appUsableStepLimits: [String: Int] = [
        "process_to_js_ready_ms": 86_400_000,
        "fonts_and_assets_ms": 86_400_000,
        "session_read_ms": 86_400_000,
        "session_read_from_storage_ms": 86_400_000,
        "cached_library_read_ms": 86_400_000,
        "first_frame_ms": 86_400_000,
        "first_content_ms": 86_400_000,
        "token_check_ms": 86_400_000,
        "stale_data_refetch_ms": 86_400_000,
        "repaint_ms": 86_400_000,
    ]

    public static func endAppUsable<Start: AppUsableStarts>(
        journey: Journey<Start>,
        usable: Bool?? = nil,
        otaFailed: Bool?? = nil,
        sameScreen: Bool?? = nil,
        processToJsReadyMs: Int?? = nil,
        fontsAndAssetsMs: Int?? = nil,
        sessionReadMs: Int?? = nil,
        sessionReadFromStorageMs: Int?? = nil,
        cachedLibraryReadMs: Int?? = nil,
        firstFrameMs: Int?? = nil,
        firstContentMs: Int?? = nil,
        tokenCheckMs: Int?? = nil,
        staleDataRefetchMs: Int?? = nil,
        repaintMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .appUsable,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "usable": EventPayload.field(usable),
                "ota_failed": EventPayload.field(otaFailed),
                "same_screen": EventPayload.field(sameScreen),
                "process_to_js_ready_ms": EventPayload.field(processToJsReadyMs),
                "fonts_and_assets_ms": EventPayload.field(fontsAndAssetsMs),
                "session_read_ms": EventPayload.field(sessionReadMs),
                "session_read_from_storage_ms": EventPayload.field(sessionReadFromStorageMs),
                "cached_library_read_ms": EventPayload.field(cachedLibraryReadMs),
                "first_frame_ms": EventPayload.field(firstFrameMs),
                "first_content_ms": EventPayload.field(firstContentMs),
                "token_check_ms": EventPayload.field(tokenCheckMs),
                "stale_data_refetch_ms": EventPayload.field(staleDataRefetchMs),
                "repaint_ms": EventPayload.field(repaintMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.appUsableStepLimits)
    }

    private static let firstFrameStepLimits: [String: Int] = [
        "first_frame_ms": 86_400_000,
        "system_setup_ms": 86_400_000,
        "process_to_js_ready_ms": 86_400_000,
        "first_render_ms": 86_400_000,
    ]

    public static func endFirstFrame<Start: FirstFrameStarts>(
        journey: Journey<Start>,
        firstFrameMs: Int?? = nil,
        systemSetupMs: Int?? = nil,
        processToJsReadyMs: Int?? = nil,
        firstRenderMs: Int?? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .firstFrame,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "first_frame_ms": EventPayload.field(firstFrameMs),
                "system_setup_ms": EventPayload.field(systemSetupMs),
                "process_to_js_ready_ms": EventPayload.field(processToJsReadyMs),
                "first_render_ms": EventPayload.field(firstRenderMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.firstFrameStepLimits)
    }

    public static func beginAppForegrounded(
        env: JourneyEnv
    ) -> StartedJourney<AppForegroundedStart> {
        let journey = Journey<AppForegroundedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .appForegrounded,
                correlationID: journey.correlationID
            )
        )
    }

    public static func beginAppBackgrounded(
        env: JourneyEnv
    ) -> StartedJourney<AppBackgroundedStart> {
        let journey = Journey<AppBackgroundedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .appBackgrounded,
                correlationID: journey.correlationID
            )
        )
    }

    public static func beginNavTapped(
        env: JourneyEnv,
        revisit: Bool?? = nil
    ) -> StartedJourney<NavTappedStart> {
        let journey = Journey<NavTappedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .navTapped,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "revisit": EventPayload.field(revisit)
                ])
            )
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
}
