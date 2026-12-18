import AltuneAuth
import Foundation
import Testing

private enum AccountReplies {
    static let user = """
        {"id":"user-2","aud":"authenticated","role":"authenticated","email":"new@altune.test",
         "email_confirmed_at":null,"phone":"","confirmed_at":null,"last_sign_in_at":null,
         "app_metadata":null,"user_metadata":null,"identities":\(identities),
         "created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z",
         "is_anonymous":false}
        """

    static let identities = """
        [{"identity_id":"i1","id":"user-2","user_id":"user-2","identity_data":null,
          "provider":"email","last_sign_in_at":null,"created_at":"2026-01-01T00:00:00Z",
          "updated_at":"2026-01-01T00:00:00Z"}]
        """

    static let withoutIdentities = user.replacingOccurrences(of: identities, with: "[]")

    static let withUnknownProvider = user.replacingOccurrences(
        of: "\"provider\":\"email\"", with: "\"provider\":\"brand_new_provider\"")
}

@Suite(.timeLimit(.minutes(1)))
struct OpenAPIAccountServerTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func server(_ transport: StubTransport) -> OpenAPIAuthServer {
        OpenAPIAuthServer(serverURL: baseURL, transport: transport)
    }

    @Test("sign-up posts the credentials, a challenge and the redirect")
    func signUpRequest() async throws {
        let transport = StubTransport(status: 200, json: AccountReplies.user)

        _ = try await server(transport).signUp(
            email: "new@altune.test", password: "pw", challenge: "chal",
            redirectTo: "altune://auth/confirm")

        #expect(transport.requests.count == 1)
        let sent = try #require(transport.requests.first)
        #expect(sent.target.hasPrefix("/auth/v1/signup?redirect_to=altune"))
        #expect(
            sent.body == [
                "email": "new@altune.test", "password": "pw", "code_challenge": "chal",
                "code_challenge_method": "S256",
            ])
        #expect(sent.authorization == nil)
    }

    @Test("a sign-up answered with a user and an identity awaits its confirmation")
    func signUpAwaits() async throws {
        let transport = StubTransport(status: 200, json: AccountReplies.user)

        let outcome = try await server(transport).signUp(
            email: "a@altune.test", password: "pw", challenge: "c", redirectTo: "r")

        #expect(outcome == .awaitingConfirmation)
    }

    @Test("a sign-up whose identity provider this app does not know still awaits its confirmation")
    func signUpWithUnknownProvider() async throws {
        let transport = StubTransport(status: 200, json: AccountReplies.withUnknownProvider)

        let outcome = try await server(transport).signUp(
            email: "a@altune.test", password: "pw", challenge: "c", redirectTo: "r")

        #expect(outcome == .awaitingConfirmation)
    }

    @Test("a sign-up answered with a user with no identity is an address that has an account")
    func signUpExists() async throws {
        let transport = StubTransport(status: 200, json: AccountReplies.withoutIdentities)

        let outcome = try await server(transport).signUp(
            email: "a@altune.test", password: "pw", challenge: "c", redirectTo: "r")

        #expect(outcome == .alreadyRegistered)
    }

    @Test("a sign-up answered with a session signs in")
    func signUpSignsIn() async throws {
        let transport = StubTransport(status: 200, json: Replies.token)

        let outcome = try await server(transport).signUp(
            email: "a@altune.test", password: "pw", challenge: "c", redirectTo: "r")

        guard case .signedIn(let session) = outcome else {
            Issue.record("expected a session, got \(outcome)")
            return
        }
        #expect(session.accessToken == "access-1")
    }

    @Test("a sign-up answered with something else is unreadable")
    func signUpUnreadable() async {
        let transport = StubTransport(status: 200, json: "{\"hello\":1}")

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).signUp(
                email: "a@altune.test", password: "pw", challenge: "c", redirectTo: "r")
        }

        #expect(failure == .unreadableReply(status: 200))
    }

    @Test(
        "a refused sign-up carries its status and code",
        arguments: [(422, "signup_disabled"), (429, "over_request_rate_limit"), (400, "bad_json")]
    )
    func signUpRefused(status: Int, code: String) async {
        let transport = StubTransport(status: status, errorCode: code)

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).signUp(
                email: "a@altune.test", password: "pw", challenge: "c", redirectTo: "r")
        }

        #expect(failure == .refused(status: status, code: code, message: "server says no"))
    }

    @Test("a password reset posts the email, a challenge and the redirect")
    func recoverRequest() async throws {
        let transport = StubTransport(status: 200, json: "{}")

        try await server(transport).requestPasswordReset(
            email: "a@altune.test", challenge: "chal", redirectTo: "altune://auth/recovery")

        let sent = try #require(transport.requests.first)
        #expect(sent.target.hasPrefix("/auth/v1/recover?redirect_to=altune"))
        #expect(
            sent.body == [
                "email": "a@altune.test", "code_challenge": "chal", "code_challenge_method": "S256",
            ])
    }

    @Test("a refused password reset carries its status", arguments: [400, 429, 503])
    func recoverRefused(status: Int) async {
        let transport = StubTransport(status: status, errorCode: "unexpected_failure")

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).requestPasswordReset(
                email: "a@altune.test", challenge: "c", redirectTo: "r")
        }

        #expect(
            failure
                == .refused(status: status, code: "unexpected_failure", message: "server says no"))
    }

    @Test("a password change is a PUT with the password and the bearer token")
    func updateRequest() async throws {
        let transport = StubTransport(status: 200, json: AccountReplies.user)

        try await server(transport).updatePassword("NewPw1!", accessToken: "access-9")

        let sent = try #require(transport.requests.first)
        #expect(sent.target == "/auth/v1/user")
        #expect(sent.body == ["password": "NewPw1!"])
        #expect(sent.authorization == "Bearer access-9")
    }

    @Test("a weak new password is told apart", arguments: [400, 422])
    func updateWeak(status: Int) async {
        let transport = StubTransport(status: status, errorCode: "weak_password")

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).updatePassword("pw", accessToken: "a")
        }

        #expect(failure == .weakPassword(message: "server says no"))
    }

    @Test("a refused password change carries its status", arguments: [401, 403, 503])
    func updateRefused(status: Int) async {
        let transport = StubTransport(status: status, errorCode: "bad_jwt")

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).updatePassword("pw", accessToken: "a")
        }

        #expect(failure == .refused(status: status, code: "bad_jwt", message: "server says no"))
    }

    @Test("a code is exchanged with the PKCE grant, the code and the verifier")
    func exchangeRequest() async throws {
        let transport = StubTransport(status: 200, json: Replies.token)

        let session = try await server(transport).exchangeCode("code-1", verifier: "verifier-1")

        let sent = try #require(transport.requests.first)
        #expect(sent.target == "/auth/v1/token?grant_type=pkce")
        #expect(sent.body == ["auth_code": "code-1", "code_verifier": "verifier-1"])
        #expect(session.user.id == "user-1")
    }

    @Test("a refused code carries its status and code")
    func exchangeRefused() async {
        let transport = StubTransport(status: 400, errorCode: "bad_code_verifier")

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).exchangeCode("c", verifier: "v")
        }

        #expect(
            failure
                == .refused(status: 400, code: "bad_code_verifier", message: "server says no"))
    }

    @Test(
        "a token hash is verified with its type",
        arguments: [(LinkType.signup, "signup"), (.email, "email"), (.recovery, "recovery")]
    )
    func verifyRequest(type: LinkType, wire: String) async throws {
        let transport = StubTransport(status: 200, json: Replies.token)

        let session = try await server(transport).verify(type: type, tokenHash: "hash-1")

        let sent = try #require(transport.requests.first)
        #expect(sent.target == "/auth/v1/verify")
        #expect(sent.body == ["type": wire, "token_hash": "hash-1"])
        #expect(session.accessToken == "access-1")
    }

    @Test("a refused token hash carries its status and code", arguments: [400, 403, 429, 503])
    func verifyRefused(status: Int) async {
        let transport = StubTransport(status: status, errorCode: "otp_expired")

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).verify(type: .signup, tokenHash: "h")
        }

        #expect(failure == .refused(status: status, code: "otp_expired", message: "server says no"))
    }

    @Test("signing out the others keeps this session")
    func signOutOthers() async throws {
        let transport = StubTransport(status: 204, json: "")

        try await server(transport).signOutOthers(accessToken: "access-9")

        #expect(transport.requests.map(\.target) == ["/auth/v1/logout?scope=others"])
        #expect(transport.requests.first?.authorization == "Bearer access-9")
    }

    @Test("the Google address is on the auth server and sends nothing")
    func googleAddress() throws {
        let transport = StubTransport(status: 200, json: "{}")

        let url = server(transport).googleAuthorizeURL(
            challenge: "chal", redirectTo: "altune://auth/callback")

        let parts = try #require(URLComponents(url: url, resolvingAgainstBaseURL: false))
        let items = parts.queryItems ?? []
        let query = Dictionary(uniqueKeysWithValues: items.map { ($0.name, $0.value) })
        #expect(parts.host == "api.altune.test")
        #expect(parts.path == "/auth/v1/authorize")
        #expect(query["provider"] == "google")
        #expect(query["redirect_to"] == "altune://auth/callback")
        #expect(query["code_challenge"] == "chal")
        #expect(query["code_challenge_method"] == "S256")
        #expect(transport.requests.isEmpty)
    }

    @Test("a server that cannot be reached is unreachable for every account call")
    func unreachable() async {
        let transport = StubTransport(failing: URLError(.notConnectedToInternet))

        let failure = await #expect(throws: AuthFailure.self) {
            try await server(transport).verify(type: .signup, tokenHash: "h")
        }

        guard case .unreachable = failure else {
            Issue.record("expected unreachable, got \(String(describing: failure))")
            return
        }
    }
}
