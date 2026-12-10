import AltuneShared
import Foundation
import HTTPTypes
import OpenAPIRuntime

struct FixedTokens: AccessTokenSource {
    let token: String?

    func accessToken() async -> String? {
        token
    }
}

/// Answers every request with one status and records what was sent.
final class StubTransport: ClientTransport, @unchecked Sendable {
    struct Sent: Equatable {
        let method: String
        let path: String
        let body: String
        let authorization: String?
    }

    private let lock = NSLock()
    private var sent: [Sent] = []
    private let status: Int
    private let failure: (any Error)?

    init(status: Int = 204, failing failure: (any Error)? = nil) {
        self.status = status
        self.failure = failure
    }

    var requests: [Sent] {
        lock.withLock { sent }
    }

    /// The client may pretty-print its JSON; tests compare it on one line with sorted keys.
    private static func compact(_ data: Data) -> String {
        guard !data.isEmpty,
            let value = try? JSONSerialization.jsonObject(with: data),
            let packed = try? JSONSerialization.data(
                withJSONObject: value, options: [.sortedKeys, .withoutEscapingSlashes])
        else { return String(bytes: data, encoding: .utf8) ?? "" }
        return String(bytes: packed, encoding: .utf8) ?? ""
    }

    func send(
        _ request: HTTPRequest,
        body: HTTPBody?,
        baseURL: URL,
        operationID: String
    ) async throws -> (HTTPResponse, HTTPBody?) {
        var data = Data()
        if let body { data = try await Data(collecting: body, upTo: 1 << 20) }
        let record = Sent(
            method: request.method.rawValue,
            path: request.path ?? "",
            body: Self.compact(data),
            authorization: request.headerFields[.authorization]
        )
        lock.withLock { sent.append(record) }
        if let failure { throw failure }
        return (HTTPResponse(status: .init(code: status)), nil)
    }
}
