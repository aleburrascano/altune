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

/// A transport that answers from a closure and remembers what it was sent.
final class StubTransport: ClientTransport, @unchecked Sendable {
    struct Sent: Equatable {
        let method: String
        let path: String
        let query: [String: String]
        let body: String
        let authorization: String?
    }

    enum Reply {
        case json(Int, String)
        case failure(any Error)
    }

    private let lock = NSLock()
    private var sent: [Sent] = []
    private let reply: @Sendable (Sent) -> Reply

    init(_ reply: @escaping @Sendable (Sent) -> Reply) {
        self.reply = reply
    }

    convenience init(status: Int = 200, json: String) {
        self.init { _ in .json(status, json) }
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
        let target = URLComponents(string: request.path ?? "")
        let query = (target?.queryItems ?? []).reduce(into: [String: String]()) {
            $0[$1.name] = $1.value ?? ""
        }
        let record = Sent(
            method: request.method.rawValue,
            path: target?.percentEncodedPath ?? "",
            query: query,
            body: Self.compact(data),
            authorization: request.headerFields[.authorization]
        )
        lock.withLock { sent.append(record) }
        switch reply(record) {
        case .failure(let error):
            throw error
        case .json(let status, let json):
            var headers = HTTPFields()
            headers[.contentType] = "application/json"
            let payload = json.isEmpty ? nil : HTTPBody(json)
            return (HTTPResponse(status: .init(code: status), headerFields: headers), payload)
        }
    }
}
