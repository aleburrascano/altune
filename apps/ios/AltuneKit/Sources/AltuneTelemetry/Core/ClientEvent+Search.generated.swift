public enum EventResultsShownErrorCode: String, EventValue, Sendable {
    case timeout
    case rateLimited = "rate_limited"
    case circuitOpen = "circuit_open"
    case other
}

public enum EventResultsShownResultsRowConfidence: String, EventValue, Sendable {
    case low
    case medium
    case high
}

public struct EventResultsShownResultsRow: EventValue, Sendable {
    public let resultSignature: String??
    public let position: Int??
    public let provider: EventProviderID??
    public let confidence: EventResultsShownResultsRowConfidence??

    public init(
        resultSignature: String?? = nil,
        position: Int?? = nil,
        provider: EventProviderID?? = nil,
        confidence: EventResultsShownResultsRowConfidence?? = nil
    ) {
        self.resultSignature = resultSignature
        self.position = position
        self.provider = provider
        self.confidence = confidence
    }

    var json: JSONValue {
        EventPayload.row([
            "result_signature": EventPayload.field(resultSignature),
            "position": EventPayload.field(position),
            "provider": EventPayload.field(provider),
            "confidence": EventPayload.field(confidence),
        ])
    }
}

public struct EventResultsShownProvidersRow: EventValue, Sendable {
    public let provider: EventProviderID??
    public let providerStatus: EventProviderStatusID??

    public init(
        provider: EventProviderID?? = nil,
        providerStatus: EventProviderStatusID?? = nil
    ) {
        self.provider = provider
        self.providerStatus = providerStatus
    }

    var json: JSONValue {
        EventPayload.row([
            "provider": EventPayload.field(provider),
            "provider_status": EventPayload.field(providerStatus),
        ])
    }
}

public enum ResultsShownStart: JourneyStart {
    public typealias Step = ResultsShownStep
    public static let eventType = EventType.resultsShown
}

public enum ResultsShownStep: String, Sendable {
    case refinedMs = "refined_ms"
}

public protocol ResultsShownStarts: JourneyStart {}

extension SearchSubmittedStart: ResultsShownStarts {}

public enum SearchSubmittedStart: JourneyStart {
    public typealias Step = SearchSubmittedStep
    public static let eventType = EventType.searchSubmitted
}

public enum SearchSubmittedStep: String, Sendable {
    case providerWaitMs = "provider_wait_ms"
    case renderMs = "render_ms"
    case tapToRequestMs = "tap_to_request_ms"
}

public enum SuggestRequestedStart: JourneyStart {
    public typealias Step = SuggestRequestedStep
    public static let eventType = EventType.suggestRequested
}

public enum SuggestRequestedStep: String, Sendable {
    case debounceWaitMs = "debounce_wait_ms"
    case renderMs = "render_ms"
}

public enum SuggestionsShownStart: JourneyStart {
    public static let eventType = EventType.suggestionsShown
}

public protocol SuggestionsShownStarts: JourneyStart {}

extension SuggestRequestedStart: SuggestionsShownStarts {}

public protocol SuggestionPickedStarts: JourneyStart {}

extension SuggestionsShownStart: SuggestionPickedStarts {}

extension ClientEvent {
    private static let resultsShownStepLimits: [String: Int] = [
        "tap_to_request_ms": 86_400_000,
        "provider_wait_ms": 86_400_000,
        "render_ms": 86_400_000,
    ]

    public static func endResultsShown<Start: ResultsShownStarts>(
        journey: Journey<Start>,
        results: [EventResultsShownResultsRow]?? = nil,
        tapToRequestMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        providerWaitMs: Int?? = nil,
        renderMs: Int?? = nil,
        failed: Bool?? = nil,
        errorCode: EventResultsShownErrorCode?? = nil,
        partial: Bool?? = nil,
        zeroResults: Bool?? = nil,
        resultCount: Int?? = nil,
        corrected: Bool?? = nil,
        requests: Int?? = nil,
        suggestRequestsPerQuery: Int?? = nil,
        pagesLoaded: Int?? = nil,
        providerCalls: Int?? = nil,
        cacheHit: Bool?? = nil,
        circuitOpenSkips: Int?? = nil,
        providers: [EventResultsShownProvidersRow]?? = nil,
        searchID: String? = nil
    ) -> ClientEvent? {
        guard let elapsedMs = journey.finish() else { return nil }
        let event = ClientEvent(
            type: .resultsShown,
            searchID: searchID,
            correlationID: journey.correlationID,
            payload: EventPayload.object([
                "results": EventPayload.field(results),
                "tap_to_request_ms": EventPayload.field(tapToRequestMs),
                "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                "provider_wait_ms": EventPayload.field(providerWaitMs),
                "render_ms": EventPayload.field(renderMs),
                "failed": EventPayload.field(failed),
                "error_code": EventPayload.field(errorCode),
                "partial": EventPayload.field(partial),
                "zero_results": EventPayload.field(zeroResults),
                "result_count": EventPayload.field(resultCount),
                "corrected": EventPayload.field(corrected),
                "requests": EventPayload.field(requests),
                "suggest_requests_per_query": EventPayload.field(suggestRequestsPerQuery),
                "pages_loaded": EventPayload.field(pagesLoaded),
                "provider_calls": EventPayload.field(providerCalls),
                "cache_hit": EventPayload.field(cacheHit),
                "circuit_open_skips": EventPayload.field(circuitOpenSkips),
                "providers": EventPayload.field(providers),
                "elapsed_ms": min(elapsedMs, 86_400_000).json,
            ])
        )
        return journey.withSteps(event, limits: Self.resultsShownStepLimits)
    }

    public static func beginResultsShown(
        env: JourneyEnv,
        results: [EventResultsShownResultsRow]?? = nil,
        tapToRequestMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        providerWaitMs: Int?? = nil,
        renderMs: Int?? = nil,
        failed: Bool?? = nil,
        errorCode: EventResultsShownErrorCode?? = nil,
        partial: Bool?? = nil,
        zeroResults: Bool?? = nil,
        resultCount: Int?? = nil,
        corrected: Bool?? = nil,
        requests: Int?? = nil,
        suggestRequestsPerQuery: Int?? = nil,
        pagesLoaded: Int?? = nil,
        providerCalls: Int?? = nil,
        cacheHit: Bool?? = nil,
        circuitOpenSkips: Int?? = nil,
        providers: [EventResultsShownProvidersRow]?? = nil,
        searchID: String? = nil
    ) -> StartedJourney<ResultsShownStart> {
        let journey = Journey<ResultsShownStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .resultsShown,
                searchID: searchID,
                correlationID: journey.correlationID,
                payload: EventPayload.object([
                    "results": EventPayload.field(results),
                    "tap_to_request_ms": EventPayload.field(tapToRequestMs),
                    "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                    "provider_wait_ms": EventPayload.field(providerWaitMs),
                    "render_ms": EventPayload.field(renderMs),
                    "failed": EventPayload.field(failed),
                    "error_code": EventPayload.field(errorCode),
                    "partial": EventPayload.field(partial),
                    "zero_results": EventPayload.field(zeroResults),
                    "result_count": EventPayload.field(resultCount),
                    "corrected": EventPayload.field(corrected),
                    "requests": EventPayload.field(requests),
                    "suggest_requests_per_query": EventPayload.field(suggestRequestsPerQuery),
                    "pages_loaded": EventPayload.field(pagesLoaded),
                    "provider_calls": EventPayload.field(providerCalls),
                    "cache_hit": EventPayload.field(cacheHit),
                    "circuit_open_skips": EventPayload.field(circuitOpenSkips),
                    "providers": EventPayload.field(providers),
                ])
            )
        )
    }

    public static func beginSearchSubmitted(
        env: JourneyEnv,
        searchID: String? = nil
    ) -> StartedJourney<SearchSubmittedStart> {
        let journey = Journey<SearchSubmittedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .searchSubmitted,
                searchID: searchID,
                correlationID: journey.correlationID
            )
        )
    }

    public static func beginSuggestRequested(
        env: JourneyEnv,
        searchID: String? = nil
    ) -> StartedJourney<SuggestRequestedStart> {
        let journey = Journey<SuggestRequestedStart>(env: env)
        return StartedJourney(
            journey: journey,
            event: ClientEvent(
                type: .suggestRequested,
                searchID: searchID,
                correlationID: journey.correlationID
            )
        )
    }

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
}
