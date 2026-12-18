import AltuneAuth
import Foundation
import HTTPTypes
import OpenAPIRuntime
import Testing

final class StubTransport: ClientTransport, @unchecked Sendable {
    struct Sent {
        let target: String
        let body: [String: String]
        let authorization: String?
    }

    private let lock = NSLock()
    private var sent: [Sent] = []
    private let reply: Result<(status: Int, json: String), any Error>

    init(status: Int, json: String) {
        reply = .success((status, json))
    }

    convenience init(status: Int, errorCode: String) {
        self.init(status: status, json: Replies.error(code: errorCode, status: status))
    }

    init(failing error: any Error) {
        reply = .failure(error)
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
        let fields = (try? JSONSerialization.jsonObject(with: data)) as? [String: String] ?? [:]
        lock.withLock {
            sent.append(
                Sent(
                    target: request.path ?? "",
                    body: fields,
                    authorization: request.headerFields[.authorization]
                )
            )
        }
        let (status, json) = try reply.get()
        var headers = HTTPFields()
        headers[.contentType] = "application/json"
        return (HTTPResponse(status: .init(code: status), headerFields: headers), HTTPBody(json))
    }
}

enum Replies {
    static let defaultMessage = "the auth server refused the request"

    static let token = """
        {"access_token":"access-1","refresh_token":"refresh-1","token_type":"bearer",
         "expires_in":3600,"expires_at":1800003600,"user":{"id":"user-1","aud":"authenticated",
         "role":"authenticated","email":"listener@altune.test","email_confirmed_at":null,
         "phone":"","confirmed_at":null,"last_sign_in_at":null,"app_metadata":null,
         "user_metadata":null,"identities":[],"created_at":"2026-01-01T00:00:00Z",
         "updated_at":"2026-01-01T00:00:00Z","is_anonymous":false}}
        """

    static let tokenWithUnknownProvider = token.replacingOccurrences(
        of: "\"identities\":[]",
        with: """
            "identities":[{"id":"user-1","provider":"brand_new_provider","last_sign_in_at":null}]
            """)

    static func error(code: String, status: Int) -> String {
        "{\"code\":\(status),\"error_code\":\"\(code)\",\"msg\":\"server says no\"}"
    }
}

@Suite(.timeLimit(.minutes(1)))
struct OpenAPIAuthServerTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func server(_ transport: StubTransport) -> OpenAPIAuthServer {
        OpenAPIAuthServer(serverURL: baseURL, transport: transport)
    }

    @Test("password sign-in posts the credentials and reads the session")
    func signIn() async throws {
        let transport = StubTransport(status: 200, json: Replies.token)

        let session = try await server(transport).signIn(email: "a@altune.test", password: "pw")

        #expect(transport.requests.map(\.target) == ["/auth/v1/token?grant_type=password"])
        #expect(transport.requests.first?.body == ["email": "a@altune.test", "password": "pw"])
        #expect(
            session
                == Session(
                    accessToken: "access-1",
                    refreshToken: "refresh-1",
                    expiresAt: Date(timeIntervalSince1970: 1_800_003_600),
                    user: AuthUser(id: "user-1", email: "listener@altune.test")
                )
        )
    }

    @Test("a person with an identity provider this app does not know still signs in")
    func signInWithUnknownProvider() async throws {
        let transport = StubTransport(status: 200, json: Replies.tokenWithUnknownProvider)

        let session = try await server(transport).signIn(email: "a@altune.test", password: "pw")

        #expect(session.accessToken == "access-1")
        #expect(session.user == AuthUser(id: "user-1", email: "listener@altune.test"))
    }

    @Test("a refresh posts only the refresh token")
    func refresh() async throws {
        let transport = StubTransport(status: 200, json: Replies.token)

        _ = try await server(transport).refresh(refreshToken: "refresh-0")

        #expect(transport.requests.map(\.target) == ["/auth/v1/token?grant_type=refresh_token"])
        #expect(transport.requests.first?.body == ["refresh_token": "refresh-0"])
    }

    @Test(
        "a refused request carries its status and the server's error code",
        arguments: [(400, "invalid_credentials"), (429, "over_request_rate_limit")]
    )
    func refusal(status: Int, code: String) async {
        let transport = StubTransport(status: status, errorCode: code)

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).signIn(email: "a@altune.test", password: "pw")
        }

        #expect(failure == .refused(status: status, code: code, message: "server says no"))
    }

    @Test("a weak password is told apart from other refusals")
    func weakPassword() async {
        let transport = StubTransport(status: 400, errorCode: "weak_password")

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).signIn(email: "a@altune.test", password: "pw")
        }

        #expect(failure == .weakPassword(message: "server says no"))
    }

    @Test("a weak password carries the reasons the server sent, in order")
    func weakPasswordReasons() async {
        let json = """
            {"code":400,"error_code":"weak_password","msg":"server says no",
             "weak_password":{"reasons":["length","characters","novel"]}}
            """
        let transport = StubTransport(status: 400, json: json)

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).signIn(email: "a@altune.test", password: "pw")
        }

        #expect(
            failure
                == .weakPassword(
                    message: "server says no", reasons: ["length", "characters", "novel"]))
    }

    @Test("a status the spec does not list is still a refusal", arguments: [500, 502])
    func undocumentedStatus(status: Int) async {
        let transport = StubTransport(status: status, json: "{}")

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).refresh(refreshToken: "r")
        }

        #expect(failure == .refused(status: status, code: nil, message: Replies.defaultMessage))
    }

    @Test(
        "a refusal whose body is not an error, or names a code this app does not know, is unreadable",
        arguments: ["<html>", "{\"code\":400,\"error_code\":\"brand_new_code\",\"msg\":\"x\"}"]
    )
    func unreadableRefusalBody(json: String) async {
        let transport = StubTransport(status: 400, json: json)

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).refresh(refreshToken: "r")
        }

        #expect(failure == .unreadableReply(status: 400))
    }

    @Test("a server that cannot be reached is unreachable")
    func unreachable() async {
        let transport = StubTransport(failing: URLError(.notConnectedToInternet))

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).refresh(refreshToken: "r")
        }

        guard case .unreachable = failure else {
            Issue.record("expected unreachable, got \(String(describing: failure))")
            return
        }
    }

    @Test("a cancelled request is cancelled, not a failure of the server")
    func cancelled() async {
        let transport = StubTransport(failing: URLError(.cancelled))

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).refresh(refreshToken: "r")
        }

        #expect(failure == .cancelled)
    }

    @Test("a 200 that is not a session is an unreadable reply")
    func unreadableSession() async {
        let transport = StubTransport(status: 200, json: "{\"hello\":1}")

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).refresh(refreshToken: "r")
        }

        #expect(failure == .unreadableReply(status: 200))
    }

    @Test("a session with no refresh token cannot be renewed, so it is unreadable")
    func missingRefreshToken() async {
        let withoutRefreshToken = "\"refresh_token\":\"refresh-1\","
        let json = Replies.token.replacingOccurrences(of: withoutRefreshToken, with: "")
        let transport = StubTransport(status: 200, json: json)

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).signIn(email: "a@altune.test", password: "pw")
        }

        #expect(failure == .unreadableReply(status: 200))
    }

    @Test("sign-out sends the access token as a bearer token and ends every session")
    func signOut() async throws {
        let transport = StubTransport(status: 204, json: "")

        try await server(transport).signOut(accessToken: "access-9")

        #expect(transport.requests.map(\.target) == ["/auth/v1/logout?scope=global"])
        #expect(transport.requests.first?.authorization == "Bearer access-9")
    }

    @Test("a refused sign-out carries its status")
    func signOutRefused() async {
        let transport = StubTransport(status: 401, errorCode: "bad_jwt")

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).signOut(accessToken: "access-9")
        }

        #expect(failure == .refused(status: 401, code: "bad_jwt", message: "server says no"))
    }

    @Test("no other request carries an authorization header")
    func tokenCallsAreNotAuthorized() async throws {
        let transport = StubTransport(status: 200, json: Replies.token)

        _ = try await server(transport).refresh(refreshToken: "r")

        #expect(transport.requests.first?.authorization == nil)
    }
}
