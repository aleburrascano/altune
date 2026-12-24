import AltuneDownload
import AltuneNetworking
import AltuneShared
import Foundation
import Testing

@testable import Altune

private struct FixedToken: AccessTokenSource {
    func accessToken() async -> String? { "tok" }
}

private final class EventsServer: URLProtocol {
    static let host = "events.altune.test"
    static let frame = """
        id: evt-7
        event: track_acquisition_started
        data: {"track_id":"t1","title":"First Light","artist":"Ada Artist"}


        """

    private static let lock = NSLock()
    nonisolated(unsafe) private static var seen: [URLRequest] = []

    static var requests: [URLRequest] {
        lock.withLock { seen }
    }

    override static func canInit(with request: URLRequest) -> Bool {
        request.url?.host == host
    }

    override static func canonicalRequest(for request: URLRequest) -> URLRequest { request }

    override func startLoading() {
        Self.lock.withLock { Self.seen.append(request) }
        guard let url = request.url,
            let response = HTTPURLResponse(
                url: url, statusCode: 200, httpVersion: nil,
                headerFields: ["Content-Type": "text/event-stream"])
        else { return }
        client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
        client?.urlProtocol(self, didLoad: Data(Self.frame.utf8))
        client?.urlProtocolDidFinishLoading(self)
    }

    override func stopLoading() {}
}

@MainActor
@Suite(.serialized, .timeLimit(.minutes(1)))
struct LiveDownloadsTests {
    private func waitUntil(_ condition: @MainActor () -> Bool) async throws {
        for _ in 0..<200 where !condition() {
            try await Task.sleep(for: .milliseconds(50))
        }
        #expect(condition())
    }

    @Test("a real stream lists the song it names, and asks again from its last event")
    func followsTheStream() async throws {
        URLProtocol.registerClass(EventsServer.self)
        defer { URLProtocol.unregisterClass(EventsServer.self) }
        let downloads = LiveDownloads.service(
            LiveDownloads.Server(
                url: try #require(URL(string: "https://\(EventsServer.host)")),
                transport: AuthTransport.makeTransport(), tokens: FixedToken()),
            hooks: DownloadHooks(
                onLibraryChanged: {}, onAudioReplaced: { _ in },
                reporting: DownloadReporting(
                    onStateChanged: { _ in { _ in } }, onEnding: { _ in { _ in } })),
            warn: { _ in })
        defer { downloads.disconnect() }

        downloads.connect()
        try await waitUntil { EventsServer.requests.count >= 2 }

        #expect(downloads.state.items.map(\.names.title) == ["First Light"])
        let asked = EventsServer.requests.map { $0.value(forHTTPHeaderField: "Last-Event-ID") }
        #expect(asked.prefix(2) == [nil, "evt-7"])
        let first = try #require(EventsServer.requests.first)
        #expect(first.url?.path == "/v1/events")
        #expect(first.value(forHTTPHeaderField: "Authorization") == "Bearer tok")
    }
}
