/// Spends the credential of an auth link, once. The same link can arrive twice (a cold start and
/// the open-URL callback, say): a second delivery of a credential that is being spent, or that
/// landed, gets the first one's outcome and sends nothing. A credential that did not land is
/// released, so the person can try the link again.
public actor LinkCompleter {
    private struct Claim {
        let id: Int
        let credential: String
        let outcome: Task<LinkOutcome, Never>
    }

    private let auth: AuthService
    private var claim: Claim?
    private var claimCount = 0

    public init(auth: AuthService) {
        self.auth = auth
    }

    public func complete(_ intent: LinkIntent) async -> LinkOutcome {
        guard let credential = intent.credentialKey else { return await spend(intent) }
        if let claim, claim.credential == credential { return await claim.outcome.value }
        claimCount += 1
        let held = Claim(
            id: claimCount,
            credential: credential,
            outcome: Task { await self.spend(intent) }
        )
        claim = held
        let outcome = await held.outcome.value
        if case .landed = outcome { return outcome }
        if claim?.id == held.id { claim = nil }
        return outcome
    }

    private func spend(_ intent: LinkIntent) async -> LinkOutcome {
        switch intent {
        case .invalid, .refused:
            return .refused
        case .code(let flow, let code):
            if flow != .oauth, let refusal = await refusalWhileSignedIn() { return refusal }
            let landing: LinkLanding = flow == .recovery ? .recovery : .signedIn
            return await land(landing) { () async throws(AuthFailure) in
                try await self.auth.exchangeCode(code)
            }
        case .hash(let type, let tokenHash):
            if let refusal = await refusalWhileSignedIn() { return refusal }
            let landing: LinkLanding = type == .recovery ? .recovery : .signedIn
            return await land(landing) { () async throws(AuthFailure) in
                try await self.auth.verifyLink(type: type, tokenHash: tokenHash)
            }
        }
    }

    /// An email link must not replace the session of whoever is signed in now.
    private func refusalWhileSignedIn() async -> LinkOutcome? {
        switch await auth.currentSession() {
        case .signedOut: return nil
        case .signedIn: return .refused
        case .unavailable(let failure): return failure.isNetwork ? .unreachable : .refused
        }
    }

    private func land(
        _ landing: LinkLanding,
        _ spend: () async throws(AuthFailure) -> Session
    ) async -> LinkOutcome {
        do {
            _ = try await spend()
            return .landed(landing)
        } catch {
            return error.isNetwork ? .unreachable : .refused
        }
    }
}
