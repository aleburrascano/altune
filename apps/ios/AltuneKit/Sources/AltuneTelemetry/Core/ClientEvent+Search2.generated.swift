public enum SuggestionsShownStart: JourneyStart {
    public static let eventType = EventType.suggestionsShown
}

public protocol SuggestionsShownStarts: JourneyStart {}

extension SuggestRequestedStart: SuggestionsShownStarts {}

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
    public typealias Step = ScrolledToEndOfPageStep
    public static let eventType = EventType.scrolledToEndOfPage
}

public enum ScrolledToEndOfPageStep: String, Sendable {
    case appendAndRenderMs = "append_and_render_ms"
    case fetchPageMs = "fetch_page_ms"
    case renderMs = "render_ms"
}

public enum ResultTappedStart: JourneyStart {
    public typealias Step = ResultTappedStep
    public static let eventType = EventType.resultTapped
}

public enum ResultTappedStep: String, Sendable {
    case artworkMs = "artwork_ms"
    case contentFetchMs = "content_fetch_ms"
    case enrichmentFetchMs = "enrichment_fetch_ms"
    case handoffRenderMs = "handoff_render_ms"
}

extension ClientEvent {
    private static let suggestionsShownStepLimits: [String: Int] = [
        "debounce_wait_ms": 86_400_000,
        "render_ms": 86_400_000,
    ]

    public static func endSuggestionsShown<Start: SuggestionsShownStarts>(
        journey: Journey<Start>,
        debounceWaitMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .suggestionsShown,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "debounce_wait_ms": EventPayload.field(debounceWaitMs),
                "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                "render_ms": EventPayload.field(renderMs),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.suggestionsShownStepLimits)
    }

    public static func beginSuggestionsShown(
        env: JourneyEnv,
        debounceWaitMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil,
        searchID: String? = nil
    ) -> StartedJourney<SuggestionsShownStart> {
        let journey = Journey<SuggestionsShownStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .suggestionsShown,
                searchID: searchID,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "debounce_wait_ms": EventPayload.field(debounceWaitMs),
                    "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                    "render_ms": EventPayload.field(renderMs),
                ])
            )
        )
    }

    public static func continueSuggestionsShown<Start: SuggestionsShownStarts>(
        journey: Journey<Start>,
        env: JourneyEnv,
        debounceWaitMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil,
        searchID: String? = nil
    ) -> StartedJourney<SuggestionsShownStart>? {
        guard let elapsedMs = journey.finish() else { return nil }
        let next = Journey<SuggestionsShownStart>(env: env.continuing(journey))
        return StartedJourney(
            journey: next,
            event: ClientEvent(
                type: .suggestionsShown,
                searchID: searchID,
                correlationID: next.correlationID,
                payload: EventPayload.object([
                    "debounce_wait_ms": EventPayload.field(debounceWaitMs),
                    "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                    "render_ms": EventPayload.field(renderMs),
                    "elapsed_ms": min(elapsedMs, 86_400_000).json,
                ])
            )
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

    private static let searchEndedStepLimits: [String: Int] = ["refined_ms": 86_400_000]

    public static func endSearchEnded<Start: SearchEndedStarts>(
        journey: Journey<Start>,
        refinedMs: Int?? = nil,
        noPick: Bool?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard journey.finish() != nil else { return nil }
        let event = ClientEvent(
            type: .searchEnded,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "refined_ms": EventPayload.field(refinedMs),
                "no_pick": EventPayload.field(noPick),
            ])
        )
        return journey.withSteps(event, limits: Self.searchEndedStepLimits)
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
}
