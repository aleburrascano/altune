import AltuneAPI
import Foundation
import OpenAPIRuntime

extension OpenAPIAuthServer {
    private static let pkceMethod = "S256"

    public func signUp(
        email: String, password: String, challenge: String, redirectTo: String
    ) async throws(AuthFailure) -> SignUpOutcome {
        let output: Operations.PostAuthV1Signup.Output
        do {
            output = try await client.postAuthV1Signup(
                Operations.PostAuthV1Signup.Input(
                    query: .init(redirectTo: redirectTo),
                    body: .json(
                        Components.Schemas.SignUpRequest(
                            codeChallenge: challenge,
                            codeChallengeMethod: Self.pkceMethod,
                            email: email,
                            password: password
                        )
                    )
                )
            )
        } catch {
            throw Self.failure(from: error)
        }
        switch output {
        case .ok(let response):
            return try Self.outcome(from: response)
        case .badRequest(let response):
            throw Self.refusal(status: 400, body: { try response.body.json })
        case .unprocessableContent(let response):
            throw Self.refusal(status: 422, body: { try response.body.json })
        case .tooManyRequests(let response):
            throw Self.refusal(status: 429, body: { try response.body.json })
        case .serviceUnavailable(let response):
            throw Self.refusal(status: 503, body: { try response.body.json })
        case .undocumented(let status, _):
            throw Self.refusal(status: status, body: { nil })
        }
    }

    public func requestPasswordReset(
        email: String, challenge: String, redirectTo: String
    ) async throws(AuthFailure) {
        let output: Operations.PostAuthV1Recover.Output
        do {
            output = try await client.postAuthV1Recover(
                Operations.PostAuthV1Recover.Input(
                    query: .init(redirectTo: redirectTo),
                    body: .json(
                        Components.Schemas.RecoverRequest(
                            codeChallenge: challenge,
                            codeChallengeMethod: Self.pkceMethod,
                            email: email
                        )
                    )
                )
            )
        } catch {
            throw Self.failure(from: error)
        }
        switch output {
        case .ok:
            return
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

    public func updatePassword(
        _ password: String, accessToken: String
    ) async throws(AuthFailure) {
        let output: Operations.PutAuthV1User.Output
        do {
            output = try await BearerToken.$current.withValue(accessToken) {
                try await client.putAuthV1User(
                    Operations.PutAuthV1User.Input(
                        body: .json(Components.Schemas.UpdateUserRequest(password: password))
                    )
                )
            }
        } catch {
            throw Self.failure(from: error)
        }
        switch output {
        case .ok:
            return
        case .badRequest(let response):
            throw Self.refusal(status: 400, body: { try response.body.json })
        case .unauthorized(let response):
            throw Self.refusal(status: 401, body: { try response.body.json })
        case .forbidden(let response):
            throw Self.refusal(status: 403, body: { try response.body.json })
        case .unprocessableContent(let response):
            throw Self.refusal(status: 422, body: { try response.body.json })
        case .serviceUnavailable(let response):
            throw Self.refusal(status: 503, body: { try response.body.json })
        case .undocumented(let status, _):
            throw Self.refusal(status: status, body: { nil })
        }
    }

    public func exchangeCode(
        _ code: String, verifier: String
    ) async throws(AuthFailure) -> Session {
        let output: Operations.PostAuthV1Token.Output
        do {
            output = try await client.postAuthV1Token(
                Operations.PostAuthV1Token.Input(
                    query: .init(grantType: .pkce),
                    body: .json(
                        Components.Schemas.TokenRequest(authCode: code, codeVerifier: verifier)
                    )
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

    public func verify(type: LinkType, tokenHash: String) async throws(AuthFailure) -> Session {
        let output: Operations.PostAuthV1Verify.Output
        do {
            output = try await client.postAuthV1Verify(
                Operations.PostAuthV1Verify.Input(
                    body: .json(
                        Components.Schemas.VerifyRequest(
                            tokenHash: tokenHash,
                            _type: Self.verifyType(type)
                        )
                    )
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
        case .forbidden(let response):
            throw Self.refusal(status: 403, body: { try response.body.json })
        case .tooManyRequests(let response):
            throw Self.refusal(status: 429, body: { try response.body.json })
        case .serviceUnavailable(let response):
            throw Self.refusal(status: 503, body: { try response.body.json })
        case .undocumented(let status, _):
            throw Self.refusal(status: status, body: { nil })
        }
    }

    private static func verifyType(_ type: LinkType) -> Components.Schemas.VerifyTypeName {
        switch type {
        case .signup: return .signup
        case .email: return .email
        case .recovery: return .recovery
        }
    }

    /// A session means signed in; a user with no identities is the server's answer for an address
    /// that already has an account, so that a sign-up cannot be used to find out who has one.
    private static func outcome(
        from response: Operations.PostAuthV1Signup.Output.Ok
    ) throws(AuthFailure) -> SignUpOutcome {
        let body: Components.Schemas.SignUpResponse
        do {
            body = try response.body.json
        } catch {
            throw .unreadableReply(status: okStatus)
        }
        switch body {
        case .TokenBody(let token):
            return .signedIn(try session(from: { token }))
        case .UserBody(let user):
            return user.identities.isEmpty ? .alreadyRegistered : .awaitingConfirmation
        }
    }
}
