import AltuneShared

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
    case renderMs = "render_ms"
    case tapToRequestMs = "tap_to_request_ms"
}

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
    private static let resultsShownStepLimits: [String: Int] = [
        "tap_to_request_ms": 86_400_000,
        "render_ms": 86_400_000,
    ]

    public static func endResultsShown<Start: ResultsShownStarts>(
        journey: Journey<Start>,
        results: [EventResultsShownResultsRow]?? = nil,
        tapToRequestMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil,
        failed: Bool?? = nil,
        errorCode: EventResultsShownErrorCode?? = nil,
        partial: Bool?? = nil,
        zeroResults: Bool?? = nil,
        resultCount: Int?? = nil,
        corrected: Bool?? = nil,
        requests: Int?? = nil,
        pagesLoaded: Int?? = nil,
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
                "render_ms": EventPayload.field(renderMs),
                "failed": EventPayload.field(failed),
                "error_code": EventPayload.field(errorCode),
                "partial": EventPayload.field(partial),
                "zero_results": EventPayload.field(zeroResults),
                "result_count": EventPayload.field(resultCount),
                "corrected": EventPayload.field(corrected),
                "requests": EventPayload.field(requests),
                "pages_loaded": EventPayload.field(pagesLoaded),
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
        renderMs: Int?? = nil,
        failed: Bool?? = nil,
        errorCode: EventResultsShownErrorCode?? = nil,
        partial: Bool?? = nil,
        zeroResults: Bool?? = nil,
        resultCount: Int?? = nil,
        corrected: Bool?? = nil,
        requests: Int?? = nil,
        pagesLoaded: Int?? = nil,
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
                    "render_ms": EventPayload.field(renderMs),
                    "failed": EventPayload.field(failed),
                    "error_code": EventPayload.field(errorCode),
                    "partial": EventPayload.field(partial),
                    "zero_results": EventPayload.field(zeroResults),
                    "result_count": EventPayload.field(resultCount),
                    "corrected": EventPayload.field(corrected),
                    "requests": EventPayload.field(requests),
                    "pages_loaded": EventPayload.field(pagesLoaded),
                ])
            )
        )
    }

    public static func continueResultsShown<Start: ResultsShownStarts>(
        journey: Journey<Start>,
        env: JourneyEnv,
        results: [EventResultsShownResultsRow]?? = nil,
        tapToRequestMs: Int?? = nil,
        serverFirstByteMs: Int?? = nil,
        renderMs: Int?? = nil,
        failed: Bool?? = nil,
        errorCode: EventResultsShownErrorCode?? = nil,
        partial: Bool?? = nil,
        zeroResults: Bool?? = nil,
        resultCount: Int?? = nil,
        corrected: Bool?? = nil,
        requests: Int?? = nil,
        pagesLoaded: Int?? = nil,
        searchID: String? = nil
    ) -> StartedJourney<ResultsShownStart>? {
        guard let elapsedMs = journey.finish() else { return nil }
        let next = Journey<ResultsShownStart>(env: env.continuing(journey))
        return StartedJourney(
            journey: next,
            event: ClientEvent(
                type: .resultsShown,
                searchID: searchID,
                correlationID: next.correlationID,
                payload: EventPayload.object([
                    "results": EventPayload.field(results),
                    "tap_to_request_ms": EventPayload.field(tapToRequestMs),
                    "server_first_byte_ms": EventPayload.field(serverFirstByteMs),
                    "render_ms": EventPayload.field(renderMs),
                    "failed": EventPayload.field(failed),
                    "error_code": EventPayload.field(errorCode),
                    "partial": EventPayload.field(partial),
                    "zero_results": EventPayload.field(zeroResults),
                    "result_count": EventPayload.field(resultCount),
                    "corrected": EventPayload.field(corrected),
                    "requests": EventPayload.field(requests),
                    "pages_loaded": EventPayload.field(pagesLoaded),
                    "elapsed_ms": min(elapsedMs, 86_400_000).json,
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

    public static func buildResultPicked(
        position: Int?? = nil,
        kind: EventResultPickedKind?? = nil,
        section: EventResultPickedSection?? = nil,
        wasTopResult: Bool?? = nil,
        via: EventResultPickedVia?? = nil,
        resultSignature: String?? = nil,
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
                "result_signature": EventPayload.field(resultSignature),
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
