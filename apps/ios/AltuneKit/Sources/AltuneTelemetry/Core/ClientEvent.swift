public typealias Payload = [String: JSONValue]

/// Every event type the server takes. Discovery types go to `/v1/discovery/events`, the rest to
/// `/v1/telemetry/events`. The lists are held to `packages/test-cases/telemetry/events.json`.
public enum EventType: String, CaseIterable, Codable, Sendable {
    case resultsShown = "results_shown"
    case resultClicked = "result_clicked"
    case play
    case skip
    case completed
    case libraryAdd = "library_add"
    case wrongAlbum = "wrong_album"
    case searchFailed = "search_failed"
    case searchDegraded = "search_degraded"

    case playbackHealth = "playback_health"
    case searchDetailHealth = "search_detail_health"
    case downloadUI = "download_ui"
    case clientError = "client_error"
    case userAction = "user_action"
    case failureShown = "failure_shown"
    case sseReconnect = "sse_reconnect"
    case outboxFlushFailed = "outbox_flush_failed"
    case downloadFailed = "download_failed"
    case screenView = "screen_view"
    case playStart = "play_start"

    public var isOperational: Bool {
        switch self {
        case .resultsShown, .resultClicked, .play, .skip, .completed, .libraryAdd, .wrongAlbum,
            .searchFailed, .searchDegraded:
            return false
        default:
            return true
        }
    }

    public var path: String {
        isOperational ? "/v1/telemetry/events" : "/v1/discovery/events"
    }
}

/// What a screen or model reports. The outbox adds the session, the id and the time.
public struct ClientEvent: Equatable, Sendable {
    public let type: EventType
    public var searchID: String?
    public var correlationID: String?
    public var payload: Payload?

    public init(
        type: EventType,
        searchID: String? = nil,
        correlationID: String? = nil,
        payload: Payload? = nil
    ) {
        self.type = type
        self.searchID = searchID
        self.correlationID = correlationID
        self.payload = payload
    }

    public static func screenView(route: String) -> ClientEvent {
        ClientEvent(type: .screenView, payload: ["route": .string(route)])
    }

    public func withSession(_ sessionID: String) -> ClientEvent {
        var event = self
        var body = payload ?? [:]
        body["session_id"] = .string(sessionID)
        event.payload = body
        return event
    }
}

/// An event as the server takes it. Encodes with the server's key names.
public struct WireEvent: Codable, Equatable, Sendable {
    public let type: EventType
    public let searchID: String?
    public let correlationID: String?
    public let payload: Payload?
    public let eventID: String
    public let clientOccurredAt: String

    public init(
        type: EventType,
        searchID: String?,
        correlationID: String?,
        payload: Payload?,
        eventID: String,
        clientOccurredAt: String
    ) {
        self.type = type
        self.searchID = searchID
        self.correlationID = correlationID
        self.payload = payload
        self.eventID = eventID
        self.clientOccurredAt = clientOccurredAt
    }

    enum CodingKeys: String, CodingKey {
        case type
        case searchID = "search_id"
        case correlationID = "correlation_id"
        case payload
        case eventID = "event_id"
        case clientOccurredAt = "client_occurred_at"
    }

    /// An operational event carries its correlation id at the top level; one found in the
    /// payload moves there (a top-level one wins). A discovery event is sent as it is.
    public static func make(
        from event: ClientEvent,
        eventID: String,
        occurredAt: String
    ) -> WireEvent {
        var correlation = event.correlationID
        var payload = event.payload
        if event.type.isOperational, case .string(let inner)? = payload?["correlation_id"] {
            if !inner.isEmpty {
                correlation = correlation ?? inner
                payload?["correlation_id"] = nil
            }
        }
        return WireEvent(
            type: event.type,
            searchID: event.searchID,
            correlationID: correlation,
            payload: payload,
            eventID: eventID,
            clientOccurredAt: occurredAt
        )
    }
}
