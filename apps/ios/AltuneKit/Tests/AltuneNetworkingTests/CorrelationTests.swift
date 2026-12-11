import AltuneAPI
import AltuneNetworking
import AltuneShared
import Foundation
import HTTPTypes
import OpenAPIRuntime
import Testing

private final class RecordingTransport: ClientTransport, @unchecked Sendable {
    private let lock = NSLock()
    private var headers: [String?] = []

    var correlationIDs: [String?] {
        lock.withLock { headers }
    }

    func send(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        let name = try #require(HTTPField.Name(CorrelationScope.headerName))
        lock.withLock { headers.append(request.headerFields[name]) }
        return (HTTPResponse(status: .noContent), nil)
    }
}

@Suite(.timeLimit(.minutes(1)))
struct CorrelationTests {
    private func client(_ transport: RecordingTransport) -> Client {
        Client(
            serverURL: URL(string: "https://api.test")!,
            transport: CorrelatedTransport(wrapping: transport))
    }

    private func send(_ client: Client) async throws {
        _ = try await client.postV1TelemetryEvents(
            .init(
                body: .json(
                    .init(
                        clientOccurredAt: "2026-12-11T08:00:00.000Z",
                        eventId: "e-1",
                        _type: .screenView)))
        ).noContent
    }

    @Test("a call outside a journey carries a fresh id, a different one each time")
    func freshIDPerCall() async throws {
        let transport = RecordingTransport()
        let api = client(transport)
        try await send(api)
        try await send(api)
        let ids = transport.correlationIDs.compactMap { $0 }
        #expect(ids.count == 2)
        #expect(Set(ids).count == 2)
        #expect(ids.allSatisfy { UUID(uuidString: $0) != nil })
    }

    @Test("a call made inside a journey carries the journey's id")
    func journeyID() async throws {
        let transport = RecordingTransport()
        let api = client(transport)
        try await CorrelationScope.run("journey-7") {
            try await send(api)
            try await Task { try await send(api) }.value
        }
        #expect(transport.correlationIDs == ["journey-7", "journey-7"])
    }

    @Test("the id of a journey does not leak to a call made after it")
    func scopeEnds() async throws {
        let transport = RecordingTransport()
        let api = client(transport)
        try await CorrelationScope.run("journey-7") { try await send(api) }
        try await send(api)
        let ids = transport.correlationIDs
        #expect(ids.first == "journey-7")
        #expect(ids.last != "journey-7")
    }

    @Test("the middleware sets the header on every request it sees")
    func middleware() async throws {
        let request = HTTPRequest(method: .get, scheme: nil, authority: nil, path: "/x")
        let name = try #require(HTTPField.Name(CorrelationScope.headerName))
        let (response, _) = try await CorrelationMiddleware().intercept(
            request, body: nil, baseURL: URL(string: "https://api.test")!, operationID: "x"
        ) { request, _, _ in
            #expect(request.headerFields[name] != nil)
            return (HTTPResponse(status: .ok), nil)
        }
        #expect(response.status == .ok)
    }
}
