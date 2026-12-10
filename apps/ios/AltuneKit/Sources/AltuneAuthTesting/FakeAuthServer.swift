import AltuneAuth
import Foundation

private func noReply(_ what: String) -> AuthFailure {
    .unreachable(message: "the fake \(what) has no reply")
}

public actor FakeAuthServer: AuthServer {
    public private(set) var signInEmails: [String] = []
    public private(set) var refreshTokens: [String] = []
    public private(set) var signOutTokens: [String] = []

    public private(set) var signUps: [SignUpCall] = []
    public private(set) var recoveries: [RecoveryCall] = []
    public private(set) var passwordUpdates: [PasswordUpdateCall] = []
    public private(set) var exchanges: [ExchangeCall] = []
    public private(set) var verifications: [VerifyCall] = []
    public private(set) var signOutOthersTokens: [String] = []

    private var signInReply: Result<Session, AuthFailure> = .failure(
        .unreachable(message: "the fake sign-in has no reply")
    )
    private var signUpReply: Result<SignUpOutcome, AuthFailure> = .failure(noReply("sign-up"))
    private var recoveryReply: Result<Void, AuthFailure> = .failure(noReply("recovery"))
    private var updateReply: Result<Void, AuthFailure> = .failure(noReply("password update"))
    private var exchangeReply: Result<Session, AuthFailure> = .failure(noReply("exchange"))
    private var verifyReply: Result<Session, AuthFailure> = .failure(noReply("verify"))
    private var signOutOthersFailure: AuthFailure?
    private var refreshReplies: [Result<Session, AuthFailure>] = []
    private var signOutFailure: AuthFailure?
    private var refreshesHeld = false
    private var heldRefreshes: [CheckedContinuation<Void, Never>] = []
    private var autoRelease: Task<Void, Never>?
    private let waitList = WaitList()

    public init() {}

    public init(acceptingAccountRequestsWith session: Session) {
        signUpReply = .success(.awaitingConfirmation)
        recoveryReply = .success(())
        updateReply = .success(())
        exchangeReply = .success(session)
        verifyReply = .success(session)
    }

    public func replyToSignIn(with reply: Result<Session, AuthFailure>) {
        signInReply = reply
    }

    public func replyToRefreshes(with replies: [Result<Session, AuthFailure>]) {
        refreshReplies = replies
    }

    public func failSignOut(with failure: AuthFailure?) {
        signOutFailure = failure
    }

    public func replyToSignUp(with reply: Result<SignUpOutcome, AuthFailure>) {
        signUpReply = reply
    }

    public func replyToRecovery(with reply: Result<Void, AuthFailure>) {
        recoveryReply = reply
    }

    public func replyToPasswordUpdate(with reply: Result<Void, AuthFailure>) {
        updateReply = reply
    }

    public func replyToExchange(with reply: Result<Session, AuthFailure>) {
        exchangeReply = reply
    }

    public func replyToVerify(with reply: Result<Session, AuthFailure>) {
        verifyReply = reply
    }

    public func failSignOutOthers(with failure: AuthFailure?) {
        signOutOthersFailure = failure
    }

    public func holdRefreshes() {
        refreshesHeld = true
        autoRelease = Task {
            guard (try? await Task.sleep(for: WaitList.defaultTimeout)) != nil else { return }
            releaseRefreshes()
        }
    }

    public func releaseRefreshes() {
        refreshesHeld = false
        autoRelease?.cancel()
        autoRelease = nil
        let waiting = heldRefreshes
        heldRefreshes = []
        for continuation in waiting {
            continuation.resume()
        }
    }

    public func waitForRefreshCalls(_ count: Int) async throws {
        let id = UUID()
        let watchdog = waitList.watchdog(
            id, what: "\(count) refresh call(s)", timeout: WaitList.defaultTimeout)
        defer { watchdog.cancel() }
        try await withTaskCancellationHandler {
            try await withCheckedThrowingContinuation { continuation in
                if refreshTokens.count >= count {
                    continuation.resume()
                } else {
                    waitList.add(id, threshold: count, continuation)
                }
            }
        } onCancel: {
            waitList.fail(id, with: CancellationError())
        }
    }

    public func signIn(email: String, password: String) async throws(AuthFailure) -> Session {
        signInEmails.append(email)
        return try signInReply.get()
    }

    public func refresh(refreshToken: String) async throws(AuthFailure) -> Session {
        refreshTokens.append(refreshToken)
        waitList.release(upTo: refreshTokens.count)
        if refreshesHeld {
            await withCheckedContinuation { heldRefreshes.append($0) }
        }
        return try nextRefreshReply().get()
    }

    public func signOut(accessToken: String) async throws(AuthFailure) {
        signOutTokens.append(accessToken)
        if let signOutFailure { throw signOutFailure }
    }

    public func signOutOthers(accessToken: String) async throws(AuthFailure) {
        signOutOthersTokens.append(accessToken)
        if let signOutOthersFailure { throw signOutOthersFailure }
    }

    public func signUp(
        email: String, password: String, challenge: String, redirectTo: String
    ) async throws(AuthFailure) -> SignUpOutcome {
        signUps.append(
            SignUpCall(
                email: email, password: password, challenge: challenge, redirectTo: redirectTo))
        return try signUpReply.get()
    }

    public func requestPasswordReset(
        email: String, challenge: String, redirectTo: String
    ) async throws(AuthFailure) {
        recoveries.append(
            RecoveryCall(email: email, challenge: challenge, redirectTo: redirectTo))
        try recoveryReply.get()
    }

    public func updatePassword(_ password: String, accessToken: String) async throws(AuthFailure) {
        passwordUpdates.append(PasswordUpdateCall(password: password, accessToken: accessToken))
        try updateReply.get()
    }

    public func exchangeCode(
        _ code: String, verifier: String
    ) async throws(AuthFailure) -> Session {
        exchanges.append(ExchangeCall(code: code, verifier: verifier))
        return try exchangeReply.get()
    }

    public func verify(type: LinkType, tokenHash: String) async throws(AuthFailure) -> Session {
        verifications.append(VerifyCall(type: type, tokenHash: tokenHash))
        return try verifyReply.get()
    }

    nonisolated public func googleAuthorizeURL(challenge: String, redirectTo: String) -> URL {
        var components = URLComponents()
        components.scheme = "https"
        components.host = "auth.altune.test"
        components.path = "/auth/v1/authorize"
        components.queryItems = [
            URLQueryItem(name: "provider", value: "google"),
            URLQueryItem(name: "redirect_to", value: redirectTo),
            URLQueryItem(name: "code_challenge", value: challenge),
            URLQueryItem(name: "code_challenge_method", value: "S256"),
        ]
        return components.url ?? URL(fileURLWithPath: "/")
    }

    private func nextRefreshReply() -> Result<Session, AuthFailure> {
        if refreshReplies.count > 1 { return refreshReplies.removeFirst() }
        return refreshReplies.first ?? .failure(.unreachable(message: "no refresh reply was set"))
    }
}
