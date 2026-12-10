import AltuneShared
import Foundation

// `URLSession.bytes` exists on Apple platforms only; swift-corelibs-foundation (Linux) has no
// `AsyncBytes`. The port keeps the rest of the module building and testing there with a fake.
#if !canImport(FoundationNetworking)

    /// Opens `GET /v1/events` with `URLSession.bytes` and hands the body over a line at a time.
    /// A line is a safe cut for UTF-8 text, and the event format ends every field with one.
    public struct URLSessionStreamOpener: StreamOpener {
        private static let unauthorizedStatus = 401

        private let baseURL: URL
        private let tokens: any AccessTokenSource
        private let session: URLSession

        public init(baseURL: URL, tokens: any AccessTokenSource, session: URLSession = .shared) {
            self.baseURL = baseURL
            self.tokens = tokens
            self.session = session
        }

        public func open(_ request: StreamRequest) async throws -> StreamOpening {
            guard let token = await tokens.accessToken() else {
                return .refused(status: Self.unauthorizedStatus, retryAfter: nil)
            }
            var urlRequest = URLRequest(url: baseURL.appendingPathComponent("v1/events"))
            urlRequest.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
            urlRequest.setValue("text/event-stream", forHTTPHeaderField: "Accept")
            if !request.lastEventID.isEmpty {
                urlRequest.setValue(request.lastEventID, forHTTPHeaderField: "Last-Event-ID")
            }
            let (bytes, response) = try await session.bytes(for: urlRequest)
            guard let http = response as? HTTPURLResponse else {
                throw URLError(.badServerResponse)
            }
            guard (200..<300).contains(http.statusCode) else {
                return .refused(
                    status: http.statusCode,
                    retryAfter: http.value(forHTTPHeaderField: "Retry-After"))
            }
            return .open(chunks: Self.lines(of: bytes))
        }

        /// A line the server sent as invalid UTF-8 reads as empty, which the parser skips.
        private static func text(of line: [UInt8]) -> String {
            String(bytes: line, encoding: .utf8) ?? ""
        }

        private static func lines(
            of bytes: URLSession.AsyncBytes
        ) -> AsyncThrowingStream<String, any Error> {
            let newline = UInt8(ascii: "\n")
            return AsyncThrowingStream { continuation in
                let reading = Task {
                    do {
                        var line: [UInt8] = []
                        for try await byte in bytes {
                            line.append(byte)
                            if byte == newline {
                                continuation.yield(Self.text(of: line))
                                line.removeAll(keepingCapacity: true)
                            }
                        }
                        if !line.isEmpty { continuation.yield(Self.text(of: line)) }
                        continuation.finish()
                    } catch {
                        continuation.finish(throwing: error)
                    }
                }
                continuation.onTermination = { _ in reading.cancel() }
            }
        }
    }

#endif
