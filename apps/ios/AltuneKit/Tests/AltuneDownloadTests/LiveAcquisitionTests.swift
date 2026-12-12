import AltuneDownload
import AltuneShared
import Foundation
import HTTPTypes
import OpenAPIRuntime
import Testing

private struct FixedToken: AccessTokenSource {
    func accessToken() async -> String? { "tok" }
}

private final class StatusTransport: ClientTransport, @unchecked Sendable {
    enum Reply {
        case json(Int, String)
        case failure(any Error)
    }

    struct Seen {
        let method: String
        let path: String
        let authorization: String?
    }

    private let lock = NSLock()
    private var seen: [Seen] = []
    private let reply: Reply

    init(_ reply: Reply) {
        self.reply = reply
    }

    var requests: [Seen] {
        lock.withLock { seen }
    }

    func send(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        lock.withLock {
            seen.append(
                Seen(
                    method: request.method.rawValue, path: request.path ?? "",
                    authorization: request.headerFields[.authorization]))
        }
        switch reply {
        case .failure(let error):
            throw error
        case .json(let status, let json):
            var headers = HTTPFields()
            headers[.contentType] = "application/json"
            let response = HTTPResponse(status: .init(code: status), headerFields: headers)
            return (response, HTTPBody(json))
        }
    }
}

@Suite(.timeLimit(.minutes(1)))
struct LiveAcquisitionTests {
    private func adapter(_ transport: StatusTransport) -> LiveAcquisition {
        LiveAcquisition(
            baseURL: URL(string: "https://api.example.test/") ?? URL(fileURLWithPath: "/"),
            transport: transport, tokens: FixedToken())
    }

    @Test("the status is a GET of the track's status path, and its answer is read")
    func statusRead() async {
        let transport = StatusTransport(
            .json(
                200,
                #"{"id":"t1","acquisition_status":"failed","failure_reason":"no match"}"#))

        let outcome = await adapter(transport).status(trackID: "t 1")

        #expect(
            outcome
                == .reported(
                    ServerStatus(trackID: "t 1", status: .failed, failureReason: "no match")))
        #expect(transport.requests.first?.method == "GET")
        #expect(transport.requests.first?.path == "/v1/tracks/t%201/status")
        #expect(transport.requests.first?.authorization == "Bearer tok")
    }

    @Test("the stage times the server measured come with a ready status")
    func statusStages() async {
        let transport = StatusTransport(
            .json(
                200,
                #"""
                {"id":"t1","acquisition_status":"ready","server_facts":{
                "completed_at":"2026-12-11T10:00:00Z","elapsed_ms":1200,"queue_wait_ms":5,
                "search_ms":7,"download_ms":900,"store_ms":40}}
                """#))

        let outcome = await adapter(transport).status(trackID: "t1")

        #expect(
            outcome
                == .reported(
                    ServerStatus(
                        trackID: "t1", status: .ready,
                        stages: AcquisitionStages(
                            queueWaitMs: 5, searchMs: 7, downloadMs: 900, storeMs: 40))))
    }

    @Test("a refusal and no connection are unavailable, and an unknown status reads as pending")
    func statusUnavailable() async {
        let gone = StatusTransport(.json(404, #"{"code":"catalog.track_not_found"}"#))
        #expect(await adapter(gone).status(trackID: "t1") == .unavailable(.notFound))

        let offline = StatusTransport(.failure(URLError(.notConnectedToInternet)))
        #expect(await adapter(offline).status(trackID: "t1") == .unavailable(.offline))

        let odd = StatusTransport(.json(200, #"{"id":"t1","acquisition_status":"odd"}"#))
        #expect(
            await adapter(odd).status(trackID: "t1")
                == .reported(ServerStatus(trackID: "t1", status: .pending)))
    }
}
