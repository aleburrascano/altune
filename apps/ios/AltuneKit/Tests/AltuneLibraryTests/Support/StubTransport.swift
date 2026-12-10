import AltuneLibrary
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
        let idempotencyKey: String?
    }

    enum Reply {
        case json(Int, String)
        case failure(any Error)
    }

    private static let idempotencyHeader = HTTPField.Name("Idempotency-Key")

    private let lock = NSLock()
    private var sent: [Sent] = []
    private let reply: @Sendable (Sent) -> Reply

    init(_ reply: @escaping @Sendable (Sent) -> Reply) {
        self.reply = reply
    }

    convenience init(status: Int = 200, json: String) {
        self.init { _ in .json(status, json) }
    }

    convenience init(failing error: any Error) {
        self.init { _ in .failure(error) }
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
            body: Self.compact(data),
            authorization: request.headerFields[.authorization],
            idempotencyKey: Self.idempotencyHeader.flatMap { request.headerFields[$0] }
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

enum Json {
    static func track(
        id: String = "t1",
        status: String = "ready",
        duration: String = "245.5",
        artwork: String = "null"
    ) -> String {
        """
        {"id":"\(id)","title":"Song","artist":"Daft Punk","identity_key":"k","album":"Discovery",
         "duration_seconds":\(duration),"added_at":"2026-01-01T00:00:00Z",
         "acquisition_status":"\(status)","artwork_url":\(artwork)}
        """
    }

    static func tracks(_ items: [String], hasMore: Bool = false, offset: Int = 0) -> String {
        """
        {"items":[\(items.joined(separator: ","))],"total":\(items.count),"limit":50,
         "offset":\(offset),"has_more":\(hasMore)}
        """
    }

    static func playlist(id: String = "p1", name: String = "Mix") -> String {
        """
        {"id":"\(id)","name":"\(name)","track_count":2,
         "preview_artwork_urls":["https://img.altune.test/a.jpg","javascript:alert(1)"],
         "created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}
        """
    }
}
