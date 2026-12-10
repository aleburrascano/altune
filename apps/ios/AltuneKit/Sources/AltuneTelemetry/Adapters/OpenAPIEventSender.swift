import AltuneAPI
import AltuneShared
import OpenAPIRuntime

/// Sends an event to its endpoint: a discovery type to `/v1/discovery/events`, every other type
/// to `/v1/telemetry/events` (`EventType.path`). The generated client's middlewares add the
/// access token, and a missing one is a 401 here so the event waits for a session.
struct OpenAPIEventSender: EventSender {
    let client: any APIProtocol
    let tokens: any AccessTokenSource

    func send(_ event: WireEvent) async throws(RequestFailure) {
        guard await tokens.accessToken() != nil else { throw .refused(.unauthorized) }
        do {
            let payload = try Self.container(event.payload)
            if event.type.isOperational {
                try await sendOperational(event, payload)
            } else {
                try await sendDiscovery(event, payload)
            }
        } catch let failure as RequestFailure {
            throw failure
        } catch {
            throw RequestFailure(from: error)
        }
    }

    private func sendOperational(
        _ event: WireEvent,
        _ payload: OpenAPIObjectContainer?
    ) async throws {
        guard let type = Components.Schemas.ClientEventType(rawValue: event.type.rawValue) else {
            throw RequestFailure.refused(.rejected)
        }
        let body = Components.Schemas.ClientEventRequest(
            clientOccurredAt: event.clientOccurredAt,
            correlationId: event.correlationID,
            eventId: event.eventID,
            payload: payload.map { .init(additionalProperties: $0) },
            searchId: event.searchID,
            _type: type
        )
        _ = try await client.postV1TelemetryEvents(.init(body: .json(body))).noContent
    }

    private func sendDiscovery(
        _ event: WireEvent,
        _ payload: OpenAPIObjectContainer?
    ) async throws {
        guard let type = Components.Schemas.EventTypeName(rawValue: event.type.rawValue) else {
            throw RequestFailure.refused(.rejected)
        }
        let body = Components.Schemas.DiscoveryEventRequest(
            clientOccurredAt: event.clientOccurredAt,
            correlationId: event.correlationID,
            eventId: event.eventID,
            payload: payload.map { .init(additionalProperties: $0) },
            searchId: event.searchID,
            _type: type
        )
        _ = try await client.postV1DiscoveryEvents(.init(body: .json(body))).noContent
    }

    private static func container(_ payload: Payload?) throws -> OpenAPIObjectContainer? {
        guard let payload else { return nil }
        return try OpenAPIObjectContainer(
            unvalidatedValue: payload.mapValues(plain))
    }

    private static func plain(_ value: JSONValue) -> (any Sendable)? {
        switch value {
        case .null:
            return nil
        case .bool(let flag):
            return flag
        case .number(let number):
            guard number.isFinite else { return nil }
            return number.rounded() == number && abs(number) < 1e15 ? Int(number) : number
        case .string(let text):
            return text
        case .array(let items):
            return items.map(plain)
        case .object(let fields):
            return fields.mapValues(plain)
        }
    }
}
