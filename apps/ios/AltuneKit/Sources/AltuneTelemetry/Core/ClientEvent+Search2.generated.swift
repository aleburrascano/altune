public protocol SuggestionPickedStarts: JourneyStart {}

extension SuggestionsShownStart: SuggestionPickedStarts {}

public enum EventResultPickedKind: String, EventValue, Sendable {
    case track
    case album
    case artist
    case unreleased
}

public enum EventResultPickedSection: String, EventValue, Sendable {
    case top
    case tracks
    case albums
    case artists
    case discover
}

public enum EventResultPickedVia: String, EventValue, Sendable {
    case click
    case libraryAdd = "library_add"
}

public protocol SearchEndedStarts: JourneyStart {}

extension ResultsShownStart: SearchEndedStarts {}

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

extension ClientEvent {
    public static func buildSuggestionPicked(
        picked: Bool?? = nil,
        pickedPosition: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .suggestionPicked,
            searchID: searchID,
            payload: EventPayload.object([
                "picked": EventPayload.field(picked),
                "picked_position": EventPayload.field(pickedPosition),
            ])
        )
    }

    public static func endSuggestionPicked<Start: SuggestionPickedStarts>(
        journey: Journey<Start>,
        picked: Bool?? = nil,
        pickedPosition: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        return ClientEvent(
            type: .suggestionPicked,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "picked": EventPayload.field(picked),
                "picked_position": EventPayload.field(pickedPosition),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
    }

    public static func buildResultPicked(
        position: Int?? = nil,
        kind: EventResultPickedKind?? = nil,
        section: EventResultPickedSection?? = nil,
        wasTopResult: Bool?? = nil,
        via: EventResultPickedVia?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .resultPicked,
            searchID: searchID,
            payload: EventPayload.object([
                "position": EventPayload.field(position),
                "kind": EventPayload.field(kind),
                "section": EventPayload.field(section),
                "was_top_result": EventPayload.field(wasTopResult),
                "via": EventPayload.field(via),
            ])
        )
    }

    public static func endSearchEnded<Start: SearchEndedStarts>(
        journey: Journey<Start>,
        refinedMs: Int?? = nil,
        noPick: Bool?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        return ClientEvent(
            type: .searchEnded,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "refined_ms": EventPayload.field(refinedMs),
                "no_pick": EventPayload.field(noPick),
            ])
        )
    }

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

    public static func buildDetailShown(
        kind: EventDetailShownKind?? = nil,
        handoffRenderMs: Int?? = nil,
        contentFetchMs: Int?? = nil,
        enrichmentFetchMs: Int?? = nil,
        artworkMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent {
        ClientEvent(
            type: .detailShown,
            searchID: searchID,
            payload: EventPayload.object([
                "kind": EventPayload.field(kind),
                "handoff_render_ms": EventPayload.field(handoffRenderMs),
                "content_fetch_ms": EventPayload.field(contentFetchMs),
                "enrichment_fetch_ms": EventPayload.field(enrichmentFetchMs),
                "artwork_ms": EventPayload.field(artworkMs),
            ])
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
}
