import AltuneShared
import Foundation

public actor AuthService {
    let server: any AuthServer
    let verifiers: any VerifierStore
    let linkHost: AuthLinkHost
    let sha256: any Sha256Digest
    private let store: any SessionStore
    private let clock: any WallClock
    private var renewalInFlight: Task<SessionRead, Never>?
    private var wakeUp: Task<Void, Never>?
    private var wakeUpGeneration = 0
    private var listeners: [UUID: AsyncStream<AuthEvent>.Continuation] = [:]

    public init(
        server: any AuthServer,
        store: any SessionStore,
        clock: any WallClock,
        verifiers: any VerifierStore,
        linkHost: AuthLinkHost,
        digest: any Sha256Digest
    ) {
        self.server = server
        self.store = store
        self.clock = clock
        self.verifiers = verifiers
        self.linkHost = linkHost
        self.sha256 = digest
    }

    public func events() -> AsyncStream<AuthEvent> {
        let (stream, continuation) = AsyncStream.makeStream(of: AuthEvent.self)
        let id = UUID()
        listeners[id] = continuation
        continuation.onTermination = { [weak self] _ in
            Task { await self?.removeListener(id) }
        }
        return stream
    }

    public func signIn(_ request: SignInRequest) async throws(AuthFailure) -> Session {
        let session = try await server.signIn(email: request.email, password: request.password)
        try await adopt(session)
        return session
    }

    /// Keeps a session the server just issued, arms its renewal and announces it.
    func adopt(_ session: Session) async throws(AuthFailure) {
        try await persist(session)
        scheduleRenewal(for: session)
        emit(.signedIn(session))
    }

    public func currentSession() async -> SessionRead {
        switch await loadHeld() {
        case .failure(let failure):
            return .unavailable(failure)
        case .success(nil):
            return .signedOut(refusal: nil)
        case .success(let held?):
            guard RenewalSchedule.isFresh(held, at: clock.now()) else { return await renew() }
            if wakeUp == nil { scheduleRenewal(for: held) }
            return .signedIn(held)
        }
    }

    public func signOut() async throws(AuthFailure) {
        switch await currentSession() {
        case .unavailable(let failure):
            throw failure
        case .signedOut:
            break
        case .signedIn(let session):
            try await revoke(session)
        }
        if case .unavailable(let failure) = await endSession(refusal: nil) {
            throw failure
        }
    }

    private func revoke(_ session: Session) async throws(AuthFailure) {
        do {
            try await server.signOut(accessToken: session.accessToken)
        } catch {
            guard error.meansSessionAlreadyGone else { throw error }
        }
    }

    private func renew() async -> SessionRead {
        if let renewalInFlight { return await renewalInFlight.value }
        let task = Task { await self.runRenewal() }
        renewalInFlight = task
        return await task.value
    }

    private func runRenewal() async -> SessionRead {
        let read = await renewIfStale()
        renewalInFlight = nil
        return read
    }

    private func renewIfStale() async -> SessionRead {
        switch await loadHeld() {
        case .failure(let failure):
            scheduleRetry()
            return .unavailable(failure)
        case .success(nil):
            return .signedOut(refusal: nil)
        case .success(let held?):
            guard !RenewalSchedule.isFresh(held, at: clock.now()) else { return .signedIn(held) }
            return await exchange(sent: held)
        }
    }

    private func exchange(sent: Session) async -> SessionRead {
        let reply: Result<Session, AuthFailure>
        do {
            reply = .success(try await server.refresh(refreshToken: sent.refreshToken))
        } catch {
            reply = .failure(error)
        }
        let held: Session?
        switch await loadHeld() {
        case .failure(let failure):
            scheduleRetry()
            return .unavailable(failure)
        case .success(let loaded):
            held = loaded
        }
        guard let held, held.sameTokens(as: sent) else {
            return held.map(SessionRead.signedIn) ?? .signedOut(refusal: nil)
        }
        switch reply {
        case .success(let renewed):
            return await keepRenewed(renewed)
        case .failure(let failure) where failure.endsSession:
            return await endSession(refusal: failure)
        case .failure(let failure):
            scheduleRetry()
            return .unavailable(failure)
        }
    }

    private func keepRenewed(_ renewed: Session) async -> SessionRead {
        do {
            try await persist(renewed)
        } catch {
            scheduleRetry()
            return .unavailable(error)
        }
        scheduleRenewal(for: renewed)
        emit(.tokenRefreshed(renewed))
        return .signedIn(renewed)
    }

    private func loadHeld() async -> Result<Session?, AuthFailure> {
        do {
            return .success(try await store.load())
        } catch .unreadable {
            _ = await endSession(refusal: nil)
            return .success(nil)
        } catch {
            return .failure(AuthFailure(storing: error))
        }
    }

    private func endSession(refusal: AuthFailure?) async -> SessionRead {
        cancelWakeUp()
        do {
            try await store.clear()
        } catch {
            return .unavailable(AuthFailure(storing: error))
        }
        emit(.signedOut)
        return .signedOut(refusal: refusal)
    }

    private func persist(_ session: Session) async throws(AuthFailure) {
        do {
            try await store.save(session)
        } catch {
            throw AuthFailure(storing: error)
        }
    }

    private func scheduleRenewal(for session: Session) {
        let delay = RenewalSchedule.renewalDelaySeconds(for: session, at: clock.now())
        scheduleWakeUp(afterSeconds: delay)
    }

    private func scheduleRetry() {
        scheduleWakeUp(afterSeconds: RenewalSchedule.retryDelaySeconds)
    }

    private func scheduleWakeUp(afterSeconds delay: TimeInterval) {
        cancelWakeUp()
        let generation = wakeUpGeneration
        let deadline = clock.now().addingTimeInterval(delay)
        let clock = clock
        wakeUp = Task { [weak self] in
            do {
                try await clock.sleep(until: deadline)
            } catch {
                return
            }
            await self?.wake(generation: generation)
        }
    }

    private func cancelWakeUp() {
        wakeUp?.cancel()
        wakeUp = nil
        wakeUpGeneration += 1
    }

    private func wake(generation: Int) async {
        guard generation == wakeUpGeneration else { return }
        wakeUp = nil
        _ = await currentSession()
    }

    private func emit(_ event: AuthEvent) {
        for continuation in listeners.values {
            continuation.yield(event)
        }
    }

    private func removeListener(_ id: UUID) {
        listeners[id] = nil
    }
}

extension Session {
    fileprivate func sameTokens(as other: Session) -> Bool {
        accessToken == other.accessToken && refreshToken == other.refreshToken
    }
}

extension AuthFailure {
    init(storing error: SessionStoreError) {
        switch error {
        case .unreadable:
            self = .storage(message: "the saved session could not be read")
        case .unavailable(let message):
            self = .storage(message: message)
        }
    }
}
