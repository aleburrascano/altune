public enum EventDetailSettledContentStatus: String, EventValue, Sendable {
    case okValue = "ok"
    case empty
    case failed
}

public enum EventDetailSettledContentKind: String, EventValue, Sendable {
    case albumTracks = "album_tracks"
    case artistContent = "artist_content"
    case relatedTracks = "related_tracks"
}

public protocol DetailSettledStarts: JourneyStart {}

extension DetailShownStart: DetailSettledStarts {}

public protocol DetailLeftStarts: JourneyStart {}

extension DetailShownStart: DetailLeftStarts {}

public enum DiscoverOpenedStart: JourneyStart {
    public static let eventType = EventType.discoverOpened
}

public enum DiscoverShownStart: JourneyStart {
    public static let eventType = EventType.discoverShown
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
    public static let eventType = EventType.addTapped
}

extension ClientEvent {
    public static func buildDetailSettled(
        contentStatus: EventDetailSettledContentStatus?? = nil,
        complete: Bool?? = nil,
        contentKind: EventDetailSettledContentKind?? = nil,
        expectedCount: Int?? = nil,
        shownCount: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .detailSettled,
            searchID: searchID,
            payload: EventPayload.object([
                "content_status": EventPayload.field(contentStatus),
                "complete": EventPayload.field(complete),
                "content_kind": EventPayload.field(contentKind),
                "expected_count": EventPayload.field(expectedCount),
                "shown_count": EventPayload.field(shownCount),
            ])
        )
    }

    public static func endDetailSettled<Start: DetailSettledStarts>(
        journey: Journey<Start>,
        contentStatus: EventDetailSettledContentStatus?? = nil,
        complete: Bool?? = nil,
        contentKind: EventDetailSettledContentKind?? = nil,
        expectedCount: Int?? = nil,
        shownCount: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .detailSettled,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "content_status": EventPayload.field(contentStatus),
                "complete": EventPayload.field(complete),
                "content_kind": EventPayload.field(contentKind),
                "expected_count": EventPayload.field(expectedCount),
                "shown_count": EventPayload.field(shownCount),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildDetailLeft(
        wrongAlbumReported: Bool?? = nil,
        mbidPresent: Bool?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .detailLeft,
            searchID: searchID,
            payload: EventPayload.object([
                "wrong_album_reported": EventPayload.field(wrongAlbumReported),
                "mbid_present": EventPayload.field(mbidPresent),
            ])
        )
    }

    public static func endDetailLeft<Start: DetailLeftStarts>(
        journey: Journey<Start>,
        wrongAlbumReported: Bool?? = nil,
        mbidPresent: Bool?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        return ClientEvent(
            type: .detailLeft,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "wrong_album_reported": EventPayload.field(wrongAlbumReported),
                "mbid_present": EventPayload.field(mbidPresent),
            ])
        )
    }

    public static func beginDiscoverOpened(
        env: JourneyEnv,
        searchID: String? = nil
    ) -> StartedJourney<DiscoverOpenedStart> {
        let journey = Journey<DiscoverOpenedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .discoverOpened,
                searchID: searchID,
                correlationID: journey.correlationID
            )
        )
    }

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

    public static func endDiscoverShown<Start: DiscoverShownStarts>(
        journey: Journey<Start>,
        cacheHit: Bool?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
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
}
