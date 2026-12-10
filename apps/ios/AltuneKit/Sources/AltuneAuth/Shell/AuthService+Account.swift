import Foundation

extension AuthService {
    private static let noSession = AuthFailure.refused(
        status: 401, code: "no_authorization", message: "no one is signed in")
    private static let noVerifier = AuthFailure.refused(
        status: 400, code: "bad_code_verifier", message: "this sign-in was not started here")

    public func signUp(_ request: SignUpRequest) async throws(AuthFailure) -> SignUpOutcome {
        let pair = try await startChallenge()
        let outcome = try await server.signUp(
            email: request.email,
            password: request.password,
            challenge: pair.challenge,
            redirectTo: linkHost.redirectURL(for: .confirm)
        )
        if case .signedIn(let session) = outcome { try await adopt(session) }
        return outcome
    }

    public func requestPasswordReset(_ request: RecoveryRequest) async throws(AuthFailure) {
        let pair = try await startChallenge()
        try await server.requestPasswordReset(
            email: request.email,
            challenge: pair.challenge,
            redirectTo: linkHost.redirectURL(for: .recovery)
        )
    }

    /// Changes the password of the signed-in person, then ends their other sessions. A second
    /// try at ending them is made before they are reported as left.
    public func updatePassword(
        _ request: NewPasswordRequest
    ) async throws(AuthFailure) -> PasswordUpdateOutcome {
        let session: Session
        switch await currentSession() {
        case .signedIn(let held): session = held
        case .signedOut: throw Self.noSession
        case .unavailable(let failure): throw failure
        }
        try await server.updatePassword(request.password, accessToken: session.accessToken)
        for _ in 0..<2 {
            do {
                try await server.signOutOthers(accessToken: session.accessToken)
                return .updated
            } catch {
                continue
            }
        }
        return .updatedOtherSessionsRemain
    }

    /// The address to open in the browser for Google sign-in. The link that comes back is
    /// spent through `LinkCompleter`.
    public func googleSignInURL() async throws(AuthFailure) -> URL {
        let pair = try await startChallenge()
        return server.googleAuthorizeURL(
            challenge: pair.challenge, redirectTo: linkHost.redirectURL(for: .oauth))
    }

    func exchangeCode(_ code: String) async throws(AuthFailure) -> Session {
        let verifier = try await loadVerifier()
        let session: Session
        do {
            session = try await server.exchangeCode(code, verifier: verifier)
        } catch {
            if !error.isNetwork { try await forgetVerifier() }
            throw error
        }
        try await forgetVerifier()
        try await adopt(session)
        return session
    }

    func verifyLink(type: LinkType, tokenHash: String) async throws(AuthFailure) -> Session {
        let session = try await server.verify(type: type, tokenHash: tokenHash)
        try await adopt(session)
        return session
    }

    private func startChallenge() async throws(AuthFailure) -> PkcePair {
        let pair = PkcePair.make(hashing: sha256)
        do {
            try await verifiers.save(pair.verifier)
        } catch {
            throw AuthFailure(storing: error)
        }
        return pair
    }

    private func loadVerifier() async throws(AuthFailure) -> String {
        let verifier: String?
        do {
            verifier = try await verifiers.load()
        } catch {
            throw AuthFailure(storing: error)
        }
        guard let verifier else { throw Self.noVerifier }
        return verifier
    }

    private func forgetVerifier() async throws(AuthFailure) {
        do {
            try await verifiers.clear()
        } catch {
            throw AuthFailure(storing: error)
        }
    }
}
