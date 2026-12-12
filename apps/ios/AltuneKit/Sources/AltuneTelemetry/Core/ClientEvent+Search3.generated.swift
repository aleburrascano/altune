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
    public static let eventType = EventType.addTapped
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

    public static func endDiscoverLeft<Start: DiscoverLeftStarts>(
        journey: Journey<Start>,
        viewedMs: Int?? = nil,
        picked: Bool?? = nil,
        section: EventDiscoverLeftSection?? = nil,
        position: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        return ClientEvent(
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

    public static func endRowShowsAdded<Start: RowShowsAddedStarts>(
        journey: Journey<Start>,
        tapToStateMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .rowShowsAdded,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "tap_to_state_ms": EventPayload.field(tapToStateMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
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
