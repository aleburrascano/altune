import AltuneShared

public typealias Payload = [String: JSONValue]

extension EventType {
    public var path: String {
        isOperational ? "/v1/telemetry/events" : "/v1/discovery/events"
    }
}

extension EventType {
    public func requirement(payload: Payload?) -> SessionRequirement {
        guard self == .screenView,
            case .string(let name)? = payload?["screen"],
            let screen = Screen(rawValue: name)
        else { return session(payload: payload) }
        return screen.isSignedIn ? session(payload: payload) : .anonymous
    }
}

public struct ClientEvent: Equatable, Sendable {
    public let type: EventType
    public var searchID: String?
    public var correlationID: String?
    public var payload: Payload?

    init(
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

    public static func screenView(_ screen: Screen) -> ClientEvent {
        buildScreenView(
            route: EventRouteID(screen.route),
            screen: EventScreenViewScreen(rawValue: screen.rawValue))
    }

    public var session: SessionRequirement {
        type.requirement(payload: payload)
    }

    public func withPayloadValue(_ key: String, _ value: JSONValue) -> ClientEvent {
        var event = self
        var body = payload ?? [:]
        body[key] = value
        event.payload = body
        return event
    }

    public func withSession(_ sessionID: String) -> ClientEvent {
        var event = self
        var body = payload ?? [:]
        body["session_id"] = .string(sessionID)
        event.payload = body
        return event
    }
}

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
