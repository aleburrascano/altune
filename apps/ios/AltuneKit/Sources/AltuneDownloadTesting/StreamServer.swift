#if !canImport(FoundationNetworking)

    import AltuneAPI
    import AltuneDownload
    import AltuneShared
    import Foundation
    import OpenAPIRuntime

    private struct FixedToken: AccessTokenSource {
        let token: String?

        func accessToken() async -> String? { token }
    }

    public final class StreamServer: URLProtocol {
        public enum Reply: Sendable {
            case open(text: String)
            case refused(status: Int, headers: [String: String])
            case fails(URLError.Code)
        }

        public enum Answer: Equatable, Sendable {
            case text(String?)
            case refused(status: Int, retryAfter: String?)
            case failed(RequestFailure?)
        }

        private static let url = URL(string: "https://events.altune.test") ?? URL(filePath: "/")
        private static let lock = NSLock()
        nonisolated(unsafe) private static var reply = Reply.fails(.unknown)
        nonisolated(unsafe) private static var seen: [URLRequest] = []

        public static var requests: [URLRequest] {
            lock.withLock { seen }
        }

        public static func startedFrame(title: String) throws -> String {
            let payload = Components.Schemas.TrackAcquisitionStarted(
                artist: "Ada Artist", title: title, trackId: "t1")
            let json = String(bytes: try JSONEncoder().encode(payload), encoding: .utf8) ?? ""
            return "id: evt-7\nevent: track_acquisition_started\ndata: \(json)\n\n"
        }

        private static func session(replying reply: Reply) -> URLSession {
            lock.withLock {
                self.reply = reply
                seen = []
            }
            let configuration = URLSessionConfiguration.ephemeral
            configuration.protocolClasses = [StreamServer.self]
            return URLSession(configuration: configuration)
        }

        public static func answer(replying reply: Reply, token: String? = "tok") async -> Answer {
            await answer(
                of: URLSessionStreamOpener(
                    serverURL: url, tokens: FixedToken(token: token),
                    session: session(replying: reply)))
        }

        package static func answer(of opener: any StreamOpener) async -> Answer {
            do {
                switch try await opener.open(StreamRequest(lastEventID: .none)) {
                case .refused(let status, let retryAfter):
                    return .refused(status: status, retryAfter: retryAfter)
                case .open(let chunks):
                    var texts = chunks.makeAsyncIterator()
                    return .text(try await texts.next())
                }
            } catch {
                return .failed(error as? RequestFailure)
            }
        }

        @MainActor
        public static func downloads(
            replying reply: Reply,
            transport: any ClientTransport,
            onStateShown: @escaping @MainActor @Sendable () -> Void
        ) -> DownloadsService {
            LiveDownloads.service(
                LiveDownloads.Server(
                    url: url, transport: transport, tokens: FixedToken(token: "tok")),
                on: LiveDownloads.Device(
                    session: session(replying: reply), clock: SystemWallClock(),
                    timers: FrozenTimers(), warn: { _ in }),
                hooks: DownloadHooks(
                    onLibraryChanged: {}, onAudioReplaced: { _ in },
                    reporting: DownloadReporting(
                        onStateChanged: { _ in { _ in onStateShown() } },
                        onEnding: { _ in { _ in } })))
        }

        override public static func canInit(with request: URLRequest) -> Bool { true }

        override public static func canonicalRequest(for request: URLRequest) -> URLRequest {
            request
        }

        override public func startLoading() {
            let reply = Self.lock.withLock {
                Self.seen.append(request)
                return Self.reply
            }
            switch reply {
            case .open(let text):
                respond(200, ["Content-Type": "text/event-stream"])
                client?.urlProtocol(self, didLoad: Data(text.utf8))
                client?.urlProtocolDidFinishLoading(self)
            case .refused(let status, let headers):
                respond(status, headers)
                client?.urlProtocolDidFinishLoading(self)
            case .fails(let code):
                client?.urlProtocol(self, didFailWithError: URLError(code))
            }
        }

        override public func stopLoading() {}

        private func respond(_ status: Int, _ headers: [String: String]) {
            let response = HTTPURLResponse(
                url: Self.url, statusCode: status, httpVersion: nil, headerFields: headers)
            guard let response else { return }
            client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
        }
    }

#endif
