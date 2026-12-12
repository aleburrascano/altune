public protocol CorrectionResolvedStarts: JourneyStart {}

extension ResultsShownStart: CorrectionResolvedStarts {}

public enum ScrolledToEndOfPageStart: JourneyStart {
    public static let eventType = EventType.scrolledToEndOfPage
}

public enum ResultTappedStart: JourneyStart {
    public static let eventType = EventType.resultTapped
}

public enum EventDetailShownKind: String, EventValue, Sendable {
    case track
    case album
    case artist
    case unreleased
}

public enum DetailShownStart: JourneyStart {
    public static let eventType = EventType.detailShown
}

public protocol DetailShownStarts: JourneyStart {}

extension ResultTappedStart: DetailShownStarts {}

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

extension ClientEvent {
    public static func endCorrectionResolved<Start: CorrectionResolvedStarts>(
        journey: Journey<Start>,
        keptCorrected: Bool?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        return ClientEvent(
            type: .correctionResolved,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "kept_corrected": EventPayload.field(keptCorrected)
            ])
        )
    }

    public static func beginScrolledToEndOfPage(
        env: JourneyEnv,
        searchID: String? = nil
    ) -> StartedJourney<ScrolledToEndOfPageStart> {
        let journey = Journey<ScrolledToEndOfPageStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .scrolledToEndOfPage,
                searchID: searchID,
                correlationID: journey.correlationID
            )
        )
    }

    public static func beginResultTapped(
        env: JourneyEnv,
        searchID: String? = nil
    ) -> StartedJourney<ResultTappedStart> {
        let journey = Journey<ResultTappedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .resultTapped,
                searchID: searchID,
                correlationID: journey.correlationID
            )
        )
    }

    public static func endDetailShown<Start: DetailShownStarts>(
        journey: Journey<Start>,
        kind: EventDetailShownKind?? = nil,
        handoffRenderMs: Int?? = nil,
        contentFetchMs: Int?? = nil,
        enrichmentFetchMs: Int?? = nil,
        artworkMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .detailShown,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "kind": EventPayload.field(kind),
                "handoff_render_ms": EventPayload.field(handoffRenderMs),
                "content_fetch_ms": EventPayload.field(contentFetchMs),
                "enrichment_fetch_ms": EventPayload.field(enrichmentFetchMs),
                "artwork_ms": EventPayload.field(artworkMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func beginDetailShown(
        env: JourneyEnv,
        kind: EventDetailShownKind?? = nil,
        handoffRenderMs: Int?? = nil,
        contentFetchMs: Int?? = nil,
        enrichmentFetchMs: Int?? = nil,
        artworkMs: Int?? = nil,
        searchID: String? = nil
    ) -> StartedJourney<DetailShownStart> {
        let journey = Journey<DetailShownStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .detailShown,
                searchID: searchID,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "kind": EventPayload.field(kind),
                    "handoff_render_ms": EventPayload.field(handoffRenderMs),
                    "content_fetch_ms": EventPayload.field(contentFetchMs),
                    "enrichment_fetch_ms": EventPayload.field(enrichmentFetchMs),
                    "artwork_ms": EventPayload.field(artworkMs),
                ])
            )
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
}
