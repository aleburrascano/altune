#if !canImport(FoundationNetworking)

    import AltuneDownload
    import AltuneShared
    import Foundation
    import OpenAPIRuntime

    private struct FixedToken: AccessTokenSource {
        let token: String?

        func accessToken() async -> String? { token }
    }

    final class StreamServer: URLProtocol {
        enum Reply {
            case open(text: String)
            case refused(status: Int, headers: [String: String])
            case fails(URLError.Code)
        }

        private static let url = URL(string: "https://events.altune.test") ?? URL(filePath: "/")
        private static let lock = NSLock()
        nonisolated(unsafe) private static var reply = Reply.fails(.unknown)
        nonisolated(unsafe) private static var seen: [URLRequest] = []

        static var requests: [URLRequest] {
            lock.withLock { seen }
        }

        static func session(replying reply: Reply) -> URLSession {
            lock.withLock {
                self.reply = reply
                seen = []
            }
            let configuration = URLSessionConfiguration.ephemeral
            configuration.protocolClasses = [StreamServer.self]
            return URLSession(configuration: configuration)
        }

        static func opener(
            replying reply: Reply, token: String? = "tok"
        ) -> URLSessionStreamOpener {
            URLSessionStreamOpener(
                serverURL: url, tokens: FixedToken(token: token),
                session: session(replying: reply))
        }

        static func server(transport: any ClientTransport) -> LiveDownloads.Server {
            LiveDownloads.Server(
                url: url, transport: transport, tokens: FixedToken(token: "tok"))
        }

        override static func canInit(with request: URLRequest) -> Bool { true }

        override static func canonicalRequest(for request: URLRequest) -> URLRequest { request }

        override func startLoading() {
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

        override func stopLoading() {}

        private func respond(_ status: Int, _ headers: [String: String]) {
            let response = HTTPURLResponse(
                url: Self.url, statusCode: status, httpVersion: nil, headerFields: headers)
            guard let response else { return }
            client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
        }
    }

#endif
