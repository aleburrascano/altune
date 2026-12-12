public enum DiscoverShownStart: JourneyStart {
    public typealias Step = DiscoverShownStep
    public static let eventType = EventType.discoverShown
}

public enum DiscoverShownStep: String, Sendable {
    case viewedMs = "viewed_ms"
}

public protocol DiscoverShownStarts: JourneyStart {}

extension DiscoverOpenedStart: DiscoverShownStarts {}

public enum EventDiscoverLeftSection: String, EventValue, Sendable {
    case top
    case tracks
    case albums
    case artists
    case discover
}

public protocol DiscoverLeftStarts: JourneyStart {}

extension DiscoverShownStart: DiscoverLeftStarts {}

public enum AddTappedStart: JourneyStart {
    public typealias Step = AddTappedStep
    public static let eventType = EventType.addTapped
}

public enum AddTappedStep: String, Sendable {
    case tapToStateMs = "tap_to_state_ms"
}

public protocol RowShowsAddedStarts: JourneyStart {}

extension AddTappedStart: RowShowsAddedStarts {}

public enum EventTrackCreatedResponseRollbackReason: String, EventValue, Sendable {
    case noneValue = "none"
    case network
    case server
    case rejected
}

public protocol TrackCreatedResponseStarts: JourneyStart {}

extension AddTappedStart: TrackCreatedResponseStarts {}

extension ClientEvent {
    public static func buildDiscoverShown(
        cacheHit: Bool?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .discoverShown,
            searchID: searchID,
            payload: EventPayload.object([
                "cache_hit": EventPayload.field(cacheHit),
                "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                "render_ms": EventPayload.field(renderMs),
            ])
        )
    }

    private static let discoverShownStepLimits: [String: Int] = ["render_ms": 86_400_000]

    public static func endDiscoverShown<Start: DiscoverShownStarts>(
        journey: Journey<Start>,
        cacheHit: Bool?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .discoverShown,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "cache_hit": EventPayload.field(cacheHit),
                "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                "render_ms": EventPayload.field(renderMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.discoverShownStepLimits)
    }

    public static func beginDiscoverShown(
        env: JourneyEnv,
        cacheHit: Bool?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil,
        searchID: String? = nil
    ) -> StartedJourney<DiscoverShownStart> {
        let journey = Journey<DiscoverShownStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .discoverShown,
                searchID: searchID,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "cache_hit": EventPayload.field(cacheHit),
                    "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                    "render_ms": EventPayload.field(renderMs),
                ])
            )
        )
    }

    public static func continueDiscoverShown<Start: DiscoverShownStarts>(
        journey: Journey<Start>,
        env: JourneyEnv,
        cacheHit: Bool?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil,
        searchID: String? = nil
    ) -> StartedJourney<DiscoverShownStart>? {
        guard let elapsedMs = journey.finish() else { return nil }
        let next = Journey<DiscoverShownStart>(env: env.continuing(journey))
        return StartedJourney(
            journey: next,
            event: ClientEvent(
                type: .discoverShown,
                searchID: searchID,
                correlationID: next.correlationID,
                payload: EventPayload.object([
                    "cache_hit": EventPayload.field(cacheHit),
                    "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                    "render_ms": EventPayload.field(renderMs),
                    "elapsed_ms": min(elapsedMs, 86_400_000).json,
                ])
            )
        )
    }

    public static func buildDiscoverLeft(
        viewedMs: Int?? = nil,
        picked: Bool?? = nil,
        section: EventDiscoverLeftSection?? = nil,
        position: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .discoverLeft,
            searchID: searchID,
            payload: EventPayload.object([
                "viewed_ms": EventPayload.field(viewedMs),
                "picked": EventPayload.field(picked),
                "section": EventPayload.field(section),
                "position": EventPayload.field(position),
            ])
        )
    }

    private static let discoverLeftStepLimits: [String: Int] = ["viewed_ms": 86_400_000]

    public static func endDiscoverLeft<Start: DiscoverLeftStarts>(
        journey: Journey<Start>,
        viewedMs: Int?? = nil,
        picked: Bool?? = nil,
        section: EventDiscoverLeftSection?? = nil,
        position: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        let event = ClientEvent(
            type: .discoverLeft,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "viewed_ms": EventPayload.field(viewedMs),
                "picked": EventPayload.field(picked),
                "section": EventPayload.field(section),
                "position": EventPayload.field(position),
            ])
        )
        return journey.withSteps(event, limits: Self.discoverLeftStepLimits)
    }

    public static func beginAddTapped(
        env: JourneyEnv,
        searchID: String? = nil
    ) -> StartedJourney<AddTappedStart> {
        let journey = Journey<AddTappedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .addTapped,
                searchID: searchID,
                correlationID: journey.correlationID
            )
        )
    }

    private static let rowShowsAddedStepLimits: [String: Int] = ["tap_to_state_ms": 86_400_000]

    public static func endRowShowsAdded<Start: RowShowsAddedStarts>(
        journey: Journey<Start>,
        tapToStateMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .rowShowsAdded,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "tap_to_state_ms": EventPayload.field(tapToStateMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.rowShowsAddedStepLimits)
    }

    public static func endTrackCreatedResponse<Start: TrackCreatedResponseStarts>(
        journey: Journey<Start>,
        confirmed: Bool?? = nil,
        serverFirstByteMs: Int?? = nil,
        rollbackReason: EventTrackCreatedResponseRollbackReason?? = nil,
        identityPinned: Bool?? = nil,
        mbidPresent: Bool?? = nil,
        catalogSourcesCount: Int?? = nil,
        isrcPresent: Bool?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .trackCreatedResponse,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "confirmed": EventPayload.field(confirmed),
                "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                "rollback_reason": EventPayload.field(rollbackReason),
                "identity_pinned": EventPayload.field(identityPinned),
                "mbid_present": EventPayload.field(mbidPresent),
                "catalog_sources_count": EventPayload.field(catalogSourcesCount),
                "isrc_present": EventPayload.field(isrcPresent),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }
}
