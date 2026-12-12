import AltuneDownload
import AltuneShared
import Foundation
import Testing

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

private struct FixedToken: AccessTokenSource {
    func accessToken() async -> String? { "tok" }
}

private class StubProtocol: URLProtocol {
    enum Reply {
        case answer(status: Int, body: String)
        case fail(URLError.Code)
    }

    private static let lock = NSLock()
    nonisolated(unsafe) private static var reply = Reply.answer(status: 202, body: "")
    nonisolated(unsafe) private static var seen: [URLRequest] = []

    static func prepare(_ reply: Reply) {
        lock.withLock {
            self.reply = reply
            seen = []
        }
    }

    static var requests: [URLRequest] {
        lock.withLock { seen }
    }

    override class func canInit(with request: URLRequest) -> Bool { true }
    override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }

    override func startLoading() {
        let reply = Self.lock.withLock {
            Self.seen.append(request)
            return Self.reply
        }
        switch reply {
        case .fail(let code):
            client?.urlProtocol(self, didFailWithError: URLError(code))
        case .answer(let status, let body):
            let response = HTTPURLResponse(
                url: request.url ?? URL(fileURLWithPath: "/"), statusCode: status,
                httpVersion: nil, headerFields: nil)
            if let response {
                client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
            }
            client?.urlProtocol(self, didLoad: Data(body.utf8))
            client?.urlProtocolDidFinishLoading(self)
        }
    }

    override func stopLoading() {}
}

@Suite(.serialized, .timeLimit(.minutes(1)))
struct URLSessionAcquisitionTests {
    private func adapter() -> URLSessionAcquisition {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.protocolClasses = [StubProtocol.self]
        return URLSessionAcquisition(
            baseURL: URL(string: "https://api.example.test/")!, tokens: FixedToken(),
            session: URLSession(configuration: configuration))
    }

    @Test("a 202 starts the download, sent as a POST with the bearer token")
    func started() async {
        StubProtocol.prepare(.answer(status: 202, body: ""))

        let outcome = await adapter().retry(trackID: "t1")

        #expect(outcome == .started)
        let request = StubProtocol.requests.first
        #expect(request?.httpMethod == "POST")
        #expect(request?.url?.absoluteString == "https://api.example.test/v1/tracks/t1/retry")
        #expect(request?.value(forHTTPHeaderField: "Authorization") == "Bearer tok")
    }

    @Test("a track id that holds a slash stays one path segment")
    func encodesTheId() async {
        StubProtocol.prepare(.answer(status: 202, body: ""))

        _ = await adapter().retry(trackID: "a/b")

        #expect(
            StubProtocol.requests.first?.url?.absoluteString
                == "https://api.example.test/v1/tracks/a%2Fb/retry")
    }

    @Test("a documented problem code names the refusal")
    func refusedByCode() async {
        StubProtocol.prepare(
            .answer(status: 409, body: #"{"code":"acquisition.job_in_flight","title":"x"}"#))

        #expect(await adapter().retry(trackID: "t1") == .refused(.alreadyRunning))
    }

    @Test("a refusal with no readable body falls back to the status")
    func refusedByStatus() async {
        StubProtocol.prepare(.answer(status: 503, body: "<html>"))

        #expect(await adapter().retry(trackID: "t1") == .refused(.server))
    }

    @Test("the status is a GET of the track's status path, and its answer is read")
    func statusRead() async {
        StubProtocol.prepare(
            .answer(
                status: 200,
                body: #"{"id":"t1","acquisition_status":"failed","failure_reason":"no match"}"#))

        let outcome = await adapter().status(trackID: "t1")

        #expect(
            outcome
                == .reported(
                    ServerStatus(trackID: "t1", status: .failed, failureReason: "no match")))
        let request = StubProtocol.requests.first
        #expect(request?.httpMethod == "GET")
        #expect(request?.url?.absoluteString == "https://api.example.test/v1/tracks/t1/status")
        #expect(request?.value(forHTTPHeaderField: "Authorization") == "Bearer tok")
    }

    @Test("the stage times the server measured come with a ready status")
    func statusStages() async {
        StubProtocol.prepare(
            .answer(
                status: 200,
                body: #"""
                    {"id":"t1","acquisition_status":"ready",
                    "server_facts":{"queue_wait_ms":5,"search_ms":7,"download_ms":900,"store_ms":40}}
                    """#))

        let outcome = await adapter().status(trackID: "t1")

        #expect(
            outcome
                == .reported(
                    ServerStatus(
                        trackID: "t1", status: .ready,
                        stages: AcquisitionStages(
                            queueWaitMs: 5, searchMs: 7, downloadMs: 900, storeMs: 40))))
    }

    @Test("a status the app cannot read, a refusal and no connection are all unavailable")
    func statusUnavailable() async {
        StubProtocol.prepare(.answer(status: 200, body: #"{"acquisition_status":"odd"}"#))
        #expect(await adapter().status(trackID: "t1") == .unavailable(.unknown))

        StubProtocol.prepare(.answer(status: 404, body: #"{"code":"catalog.track_not_found"}"#))
        #expect(await adapter().status(trackID: "t1") == .unavailable(.notFound))

        StubProtocol.prepare(.fail(.notConnectedToInternet))
        #expect(await adapter().status(trackID: "t1") == .unavailable(.offline))
    }

    @Test("no answer in time and no connection are told apart")
    func network() async {
        StubProtocol.prepare(.fail(.timedOut))
        #expect(await adapter().retry(trackID: "t1") == .refused(.timeout))

        StubProtocol.prepare(.fail(.notConnectedToInternet))
        #expect(await adapter().retry(trackID: "t1") == .refused(.offline))
    }
}
