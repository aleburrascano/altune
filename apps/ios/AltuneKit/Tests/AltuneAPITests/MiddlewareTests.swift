import AltuneAPI
import AltuneShared
import Foundation
import HTTPTypes
import OpenAPIRuntime
import Testing

@Suite(.timeLimit(.minutes(1)))
struct MiddlewareTests {
    private struct FixedTokens: AccessTokenSource {
        let token: String?

        func accessToken() async -> String? { token }
    }

    private let base = URL(string: "https://api.example.test")!

    private func send(
        through middleware: some ClientMiddleware,
        operation: String = "get/v1/tracks",
        reply status: HTTPResponse.Status = .ok,
        body: String = "{}"
    ) async throws -> (request: HTTPRequest, body: String) {
        let seen = Seen()
        let (_, replyBody) = try await middleware.intercept(
            HTTPRequest(method: .get, scheme: nil, authority: nil, path: "/v1/tracks"),
            body: nil, baseURL: base, operationID: operation
        ) { request, _, _ in
            seen.request = request
            return (HTTPResponse(status: status), HTTPBody(body))
        }
        var text = ""
        if let replyBody {
            let data = try await Data(collecting: replyBody, upTo: 1 << 20)
            text = try #require(String(bytes: data, encoding: .utf8))
        }
        return (try #require(seen.request), text)
    }

    private final class Seen: @unchecked Sendable {
        var request: HTTPRequest?
    }

    @Test("the signed-in person's token is sent as a bearer header")
    func sendsToken() async throws {
        let sent = try await send(through: AccessTokenMiddleware(tokens: FixedTokens(token: "abc")))

        #expect(sent.request.headerFields[.authorization] == "Bearer abc")
    }

    @Test("with nobody signed in no authorization header is sent")
    func noToken() async throws {
        let sent = try await send(through: AccessTokenMiddleware(tokens: FixedTokens(token: nil)))

        #expect(sent.request.headerFields[.authorization] == nil)
    }

    @Test(
        "a refused request becomes a typed failure carrying the status",
        arguments: [400, 401, 404, 429, 503])
    func refuses(status: Int) async {
        await #expect(throws: RefusedByServer(status: status)) {
            try await send(through: RefusalMiddleware(), reply: HTTPResponse.Status(code: status))
        }
    }

    @Test(
        "a refusal carries the problem code of its body, and none when the body has no code",
        arguments: [
            (#"{"code":"acquisition.paused","title":"no"}"#, "acquisition.paused"),
            ("<html>", nil),
            ("{\"code\":\"\(String(repeating: "x", count: 100_000))\"}", nil),
        ])
    func refusalCode(body: String, code: String?) async {
        await #expect(throws: RefusedByServer(status: 503, code: code)) {
            try await send(through: RefusalMiddleware(), reply: .serviceUnavailable, body: body)
        }
    }

    @Test("a successful reply passes through untouched")
    func passes() async throws {
        let sent = try await send(through: RefusalMiddleware(), reply: .created, body: "{\"a\":1}")

        #expect(sent.body == "{\"a\":1}")
    }

    @Test("an unknown enum value is replaced only for the operation that has a rule")
    func fallbackPerOperation() async throws {
        let middleware = EnumFallbackMiddleware(rulesByOperation: [
            "get/v1/tracks": [EnumRule(key: "kind", known: ["track"], fallback: .use("track"))]
        ])
        let json = "{\"kind\":\"podcast\"}"

        let ruled = try await send(through: middleware, body: json)
        let other = try await send(through: middleware, operation: "get/v1/other", body: json)

        #expect(ruled.body == "{\"kind\":\"track\"}")
        #expect(other.body == json)
    }

    @Test("a refused reply is not rewritten")
    func fallbackSkipsFailures() async throws {
        let middleware = EnumFallbackMiddleware(rulesByOperation: [
            "get/v1/tracks": [EnumRule(key: "kind", known: ["track"], fallback: .use("track"))]
        ])
        let json = "{\"kind\":\"podcast\"}"

        let sent = try await send(through: middleware, reply: .badRequest, body: json)

        #expect(sent.body == json)
    }
}
