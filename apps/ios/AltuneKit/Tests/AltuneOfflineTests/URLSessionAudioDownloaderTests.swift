import AltuneOffline
import AltuneOfflineTesting
import Foundation
import Testing

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

private class StubProtocol: URLProtocol {
    enum Reply {
        case answer(status: Int, body: Data)
        case fail(URLError.Code)
        /// Never answers, as a stalled connection.
        case stall
    }

    private static let lock = NSLock()
    nonisolated(unsafe) private static var reply = Reply.stall

    static func prepare(_ reply: Reply) {
        lock.withLock { self.reply = reply }
    }

    override class func canInit(with request: URLRequest) -> Bool { true }
    override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }

    override func startLoading() {
        switch Self.lock.withLock({ Self.reply }) {
        case .stall:
            break
        case .fail(let code):
            client?.urlProtocol(self, didFailWithError: URLError(code))
        case .answer(let status, let body):
            let response = HTTPURLResponse(
                url: request.url ?? URL(fileURLWithPath: "/"), statusCode: status,
                httpVersion: nil, headerFields: nil)
            if let response {
                client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
            }
            client?.urlProtocol(self, didLoad: body)
            client?.urlProtocolDidFinishLoading(self)
        }
    }

    override func stopLoading() {}
}

@Suite(.serialized, .timeLimit(.minutes(1)))
struct URLSessionAudioDownloaderTests {
    private static let link = URL(string: "https://audio.altune.test/t1.m4a?sig=secret")

    private func downloader() -> URLSessionAudioDownloader {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.protocolClasses = [StubProtocol.self]
        return URLSessionAudioDownloader(session: URLSession(configuration: configuration))
    }

    private func fetch(
        _ store: InMemoryFileStore, timeout: Double = 5
    ) async throws(DownloadFailure) {
        guard let link = Self.link else { throw DownloadFailure.ioFailure }
        try await downloader().fetch(
            link, into: store, directory: "offline-audio", name: "t1.m4a.tmp",
            timeoutSeconds: timeout)
    }

    @Test("a good answer becomes the named file")
    func succeeds() async throws {
        StubProtocol.prepare(.answer(status: 200, body: Data("audio bytes".utf8)))
        let store = InMemoryFileStore()
        try await fetch(store)
        #expect(
            try store.read("offline-audio", "t1.m4a.tmp", maxBytes: 100) == Data("audio bytes".utf8)
        )
    }

    @Test("a refusal by the storage server is reported with its status and leaves no file")
    func refused() async {
        StubProtocol.prepare(.answer(status: 403, body: Data("denied".utf8)))
        let store = InMemoryFileStore()
        await #expect(throws: DownloadFailure.status(403)) { try await fetch(store) }
        #expect(store.names(in: "offline-audio").isEmpty)
    }

    @Test("a lost connection is a transport failure")
    func connectionLost() async {
        StubProtocol.prepare(.fail(.notConnectedToInternet))
        let store = InMemoryFileStore()
        await #expect(throws: DownloadFailure.transport) { try await fetch(store) }
        #expect(store.names(in: "offline-audio").isEmpty)
    }

    @Test("a server that stalls is given up on at the deadline")
    func deadline() async {
        StubProtocol.prepare(.stall)
        let store = InMemoryFileStore()
        await #expect(throws: DownloadFailure.timedOut) { try await fetch(store, timeout: 0.3) }
        #expect(store.names(in: "offline-audio").isEmpty)
    }

    @Test("a cancelled download ends as cancelled")
    func cancelled() async {
        StubProtocol.prepare(.stall)
        let store = InMemoryFileStore()
        let task = Task { () async -> DownloadFailure? in
            do throws(DownloadFailure) {
                try await fetch(store, timeout: 30)
                return nil
            } catch {
                return error
            }
        }
        try? await Task.sleep(for: .milliseconds(100))
        task.cancel()
        #expect(await task.value == .cancelled)
        #expect(store.names(in: "offline-audio").isEmpty)
    }
}
