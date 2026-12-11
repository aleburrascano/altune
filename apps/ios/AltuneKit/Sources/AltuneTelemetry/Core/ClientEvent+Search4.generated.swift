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
    public static func buildRowShowsAdded(
        tapToStateMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .rowShowsAdded,
            searchID: searchID,
            payload: EventPayload.object([
                "tap_to_state_ms": EventPayload.field(tapToStateMs)
            ])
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

    public static func buildTrackCreatedResponse(
        confirmed: Bool?? = nil,
        serverFirstByteMs: Int?? = nil,
        rollbackReason: EventTrackCreatedResponseRollbackReason?? = nil,
        identityPinned: Bool?? = nil,
        mbidPresent: Bool?? = nil,
        catalogSourcesCount: Int?? = nil,
        isrcPresent: Bool?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .trackCreatedResponse,
            searchID: searchID,
            payload: EventPayload.object([
                "confirmed": EventPayload.field(confirmed),
                "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                "rollback_reason": EventPayload.field(rollbackReason),
                "identity_pinned": EventPayload.field(identityPinned),
                "mbid_present": EventPayload.field(mbidPresent),
                "catalog_sources_count": EventPayload.field(catalogSourcesCount),
                "isrc_present": EventPayload.field(isrcPresent),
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
