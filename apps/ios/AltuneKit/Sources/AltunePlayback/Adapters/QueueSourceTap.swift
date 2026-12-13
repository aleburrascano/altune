import AltuneAPI
import Foundation
import HTTPTypes
import OpenAPIRuntime

enum QueueSourceWire {
    private struct Envelope: Decodable {
        let source: Components.Schemas.QueueSourceDTO?
    }

    static func decode(_ body: Data) -> QueueSource? {
        guard let source = (try? JSONDecoder().decode(Envelope.self, from: body))?.source else {
            return nil
        }
        switch source {
        case .library:
            return .library
        case .playlist(let playlist):
            return .playlist(id: playlist.playlistId, name: playlist.name)
        case .search(let search):
            return .search(query: search.query)
        }
    }

    static func request(_ source: QueueSource) -> Components.Schemas.QueueSourceRequest {
        switch source {
        case .library:
            return .init(kind: .library)
        case .playlist(let id, let name):
            return .init(kind: .playlist, name: name, playlistId: id)
        case .search(let query):
            return .init(kind: .search, query: query)
        }
    }

    static func inject(_ source: QueueSource?, into body: Data) -> Data {
        guard var object = (try? JSONSerialization.jsonObject(with: body)) as? [String: Any]
        else { return body }
        if let source, let data = try? JSONEncoder().encode(request(source)),
            let wire = try? JSONSerialization.jsonObject(with: data)
        {
            object["source"] = wire
        } else {
            object["source"] = NSNull()
        }
        return (try? JSONSerialization.data(withJSONObject: object)) ?? body
    }
}

actor QueueSourceTap {
    private var latest: QueueSource?
    private var outgoing: QueueSource?

    func record(_ source: QueueSource?) {
        latest = source
    }

    func take() -> QueueSource? {
        defer { latest = nil }
        return latest
    }

    func willSave(_ source: QueueSource?) {
        outgoing = source
    }

    func saving() -> QueueSource? {
        outgoing
    }
}

struct QueueSourceMiddleware: ClientMiddleware {
    private static let largestBody = 8 << 20

    let tap: QueueSourceTap

    func intercept(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String,
        next: @Sendable (HTTPRequest, HTTPBody?, URL) async throws -> (HTTPResponse, HTTPBody?)
    ) async throws -> (HTTPResponse, HTTPBody?) {
        if operationID == Operations.PutV1PlaybackQueueState.id, let body {
            let data = try await Data(collecting: body, upTo: Self.largestBody)
            let sent = QueueSourceWire.inject(await tap.saving(), into: data)
            return try await next(request, HTTPBody(sent), baseURL)
        }
        let (response, responseBody) = try await next(request, body, baseURL)
        guard operationID == Operations.GetV1PlaybackQueueState.id, let responseBody,
            response.status.kind == .successful
        else { return (response, responseBody) }
        let data = try await Data(collecting: responseBody, upTo: Self.largestBody)
        await tap.record(QueueSourceWire.decode(data))
        return (response, HTTPBody(data))
    }
}
