import AltuneAPI
import Foundation
import OpenAPIRuntime

public struct OpenAPIAuthServer: AuthServer {
    let client: any APIProtocol
    private let serverURL: URL

    public init(client: any APIProtocol, serverURL: URL) {
        self.client = client
        self.serverURL = serverURL
    }

    public init(serverURL: URL, transport: any ClientTransport) {
        self.init(
            client: Client.forServer(
                at: serverURL,
                transport: transport,
                middlewares: [
                    BearerTokenMiddleware(),
                    EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation),
                ]
            ),
            serverURL: serverURL
        )
    }

    public func googleAuthorizeURL(challenge: String, redirectTo: String) -> URL {
        var components = URLComponents(
            url: serverURL.appending(path: "auth/v1/authorize"), resolvingAgainstBaseURL: false)
        components?.queryItems = [
            URLQueryItem(name: "provider", value: "google"),
            URLQueryItem(name: "redirect_to", value: redirectTo),
            URLQueryItem(name: "code_challenge", value: challenge),
            URLQueryItem(name: "code_challenge_method", value: "S256"),
        ]
        return components?.url ?? serverURL
    }

    public func signIn(email: String, password: String) async throws(AuthFailure) -> Session {
        let request = Components.Schemas.TokenRequest(email: email, password: password)
        return try await exchange(grantType: .password, request: request)
    }

    public func refresh(refreshToken: String) async throws(AuthFailure) -> Session {
        let request = Components.Schemas.TokenRequest(refreshToken: refreshToken)
        return try await exchange(grantType: .refreshToken, request: request)
    }

    public func signOut(accessToken: String) async throws(AuthFailure) {
        try await logout(scope: .global, accessToken: accessToken)
    }

    public func signOutOthers(accessToken: String) async throws(AuthFailure) {
        try await logout(scope: .others, accessToken: accessToken)
    }

    private func logout(
        scope: Operations.PostAuthV1Logout.Input.Query.ScopePayload,
        accessToken: String
    ) async throws(AuthFailure) {
        let output: Operations.PostAuthV1Logout.Output
        do {
            output = try await BearerToken.$current.withValue(accessToken) {
                try await client.postAuthV1Logout(
                    Operations.PostAuthV1Logout.Input(query: .init(scope: scope))
                )
            }
        } catch {
            throw Self.failure(from: error)
        }
        switch output {
        case .noContent:
            return
        case .badRequest(let response):
            throw Self.refusal(status: 400, body: { try response.body.json })
        case .unauthorized(let response):
            throw Self.refusal(status: 401, body: { try response.body.json })
        case .forbidden(let response):
            throw Self.refusal(status: 403, body: { try response.body.json })
        case .serviceUnavailable(let response):
            throw Self.refusal(status: 503, body: { try response.body.json })
        case .undocumented(let status, _):
            throw Self.refusal(status: status, body: { nil })
        }
    }

    private func exchange(
        grantType: Operations.PostAuthV1Token.Input.Query.GrantTypePayload,
        request: Components.Schemas.TokenRequest
    ) async throws(AuthFailure) -> Session {
        let output: Operations.PostAuthV1Token.Output
        do {
            output = try await client.postAuthV1Token(
                Operations.PostAuthV1Token.Input(
                    query: .init(grantType: grantType),
                    body: .json(request)
                )
            )
        } catch {
            throw Self.failure(from: error)
        }
        switch output {
        case .ok(let response):
            return try Self.session(from: { try response.body.json })
        case .badRequest(let response):
            throw Self.refusal(status: 400, body: { try response.body.json })
        case .tooManyRequests(let response):
            throw Self.refusal(status: 429, body: { try response.body.json })
        case .serviceUnavailable(let response):
            throw Self.refusal(status: 503, body: { try response.body.json })
        case .undocumented(let status, _):
            throw Self.refusal(status: status, body: { nil })
        }
    }

    static func session(
        from body: () throws -> Components.Schemas.TokenBody
    ) throws(AuthFailure) -> Session {
        let token: Components.Schemas.TokenBody
        do {
            token = try body()
        } catch {
            throw .unreadableReply(status: okStatus)
        }
        guard let refreshToken = token.refreshToken, !refreshToken.isEmpty else {
            throw .unreadableReply(status: okStatus)
        }
        let email = token.user.email.isEmpty ? nil : token.user.email
        return Session(
            accessToken: token.accessToken,
            refreshToken: refreshToken,
            expiresAt: Date(timeIntervalSince1970: TimeInterval(token.expiresAt)),
            user: AuthUser(id: token.user.id, email: email)
        )
    }

    static let okStatus = 200
    private static let defaultRefusal = "the auth server refused the request"

    static func refusal(
        status: Int,
        body: () throws -> Components.Schemas.ErrorBody?
    ) -> AuthFailure {
        guard let error = try? body() else {
            return .refused(status: status, code: nil, message: defaultRefusal)
        }
        if error.errorCode == .weakPassword || error.weakPassword != nil {
            return .weakPassword(message: error.msg, reasons: error.weakPassword?.reasons ?? [])
        }
        return .refused(status: status, code: error.errorCode.rawValue, message: error.msg)
    }

    static func failure(from error: any Error) -> AuthFailure {
        guard let clientError = error as? ClientError else {
            return error is CancellationError
                ? .cancelled : .unreachable(message: error.localizedDescription)
        }
        let cause = clientError.underlyingError
        if cause is CancellationError || (cause as? URLError)?.code == .cancelled {
            return .cancelled
        }
        if cause is DecodingError {
            return .unreadableReply(status: Int(clientError.response?.status.code ?? 0))
        }
        return .unreachable(message: cause.localizedDescription)
    }
}
