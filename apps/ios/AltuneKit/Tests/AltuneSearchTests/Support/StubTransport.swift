import AltuneSearch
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

        static func wire(_ status: Int, _ body: some Encodable) -> Reply {
            .json(status, WireBody.encoded(body))
        }

        static func empty(_ status: Int) -> Reply {
            .json(status, "")
        }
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

    convenience init(status: Int = 200, wire body: some Encodable) {
        let json = WireBody.encoded(body)
        self.init { _ in .json(status, json) }
    }

    convenience init(refusing status: Int) {
        self.init(status: status, wire: WireBody.problem(status: status))
    }

    convenience init(emptyReply status: Int) {
        self.init(status: status, json: "")
    }

    convenience init(failing error: any Error) {
        self.init { _ in .failure(error) }
    }

    var requests: [Sent] {
        lock.withLock { sent }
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
            body: String(bytes: data, encoding: .utf8) ?? "",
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
