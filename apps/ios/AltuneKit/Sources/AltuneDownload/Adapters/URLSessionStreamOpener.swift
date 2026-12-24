#if !canImport(FoundationNetworking)

    import AltuneAPI
    import AltuneShared
    import Foundation

    package struct URLSessionStreamOpener: StreamOpener {
        private static let unauthorizedStatus = 401

        private let serverURL: URL
        private let tokens: any AccessTokenSource
        private let session: URLSession

        package init(serverURL: URL, tokens: any AccessTokenSource, session: URLSession) {
            self.serverURL = serverURL
            self.tokens = tokens
            self.session = session
        }

        package func open(_ request: StreamRequest) async throws(RequestFailure) -> StreamOpening {
            guard let token = await tokens.accessToken() else {
                return .refused(status: Self.unauthorizedStatus, retryAfter: nil)
            }
            let (bytes, reply) = try await answer(request.urlRequest(to: serverURL, token: token))
            guard (200..<300).contains(reply.statusCode) else {
                return .refused(
                    status: reply.statusCode,
                    retryAfter: reply.value(forHTTPHeaderField: "Retry-After"))
            }
            return .open(chunks: bytes.textChunks())
        }

        private func answer(
            _ request: URLRequest
        ) async throws(RequestFailure) -> (URLSession.AsyncBytes, HTTPURLResponse) {
            do {
                let (bytes, response) = try await session.bytes(for: request)
                guard let reply = response as? HTTPURLResponse else {
                    throw RequestFailure.unreadableReply
                }
                return (bytes, reply)
            } catch {
                throw RequestFailure(from: error)
            }
        }
    }

#endif
