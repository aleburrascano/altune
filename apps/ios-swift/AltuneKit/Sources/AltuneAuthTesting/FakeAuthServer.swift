import AltuneAuth

public actor FakeAuthServer: AuthServer {
    private struct CallWatcher {
        let count: Int
        let continuation: CheckedContinuation<Void, Never>
    }

    public private(set) var signInEmails: [String] = []
    public private(set) var refreshTokens: [String] = []
    public private(set) var signOutTokens: [String] = []

    private var signInReply: Result<Session, AuthFailure> = .failure(
        .unreachable(message: "the fake sign-in has no reply")
    )
    private var refreshReplies: [Result<Session, AuthFailure>] = []
    private var signOutFailure: AuthFailure?
    private var refreshesHeld = false
    private var heldRefreshes: [CheckedContinuation<Void, Never>] = []
    private var watchers: [CallWatcher] = []

    public init() {}

    public func replyToSignIn(with reply: Result<Session, AuthFailure>) {
        signInReply = reply
    }

    public func replyToRefreshes(with replies: [Result<Session, AuthFailure>]) {
        refreshReplies = replies
    }

    public func failSignOut(with failure: AuthFailure?) {
        signOutFailure = failure
    }

    public func holdRefreshes() {
        refreshesHeld = true
    }

    public func releaseRefreshes() {
        refreshesHeld = false
        let waiting = heldRefreshes
        heldRefreshes = []
        for continuation in waiting {
            continuation.resume()
        }
    }

    public func waitForRefreshCalls(_ count: Int) async {
        guard refreshTokens.count < count else { return }
        await withCheckedContinuation { continuation in
            watchers.append(CallWatcher(count: count, continuation: continuation))
        }
    }

    public func signIn(email: String, password: String) async throws(AuthFailure) -> Session {
        signInEmails.append(email)
        return try signInReply.get()
    }

    public func refresh(refreshToken: String) async throws(AuthFailure) -> Session {
        refreshTokens.append(refreshToken)
        let ready = watchers.filter { $0.count <= refreshTokens.count }
        watchers.removeAll { $0.count <= refreshTokens.count }
        for watcher in ready {
            watcher.continuation.resume()
        }
        if refreshesHeld {
            await withCheckedContinuation { heldRefreshes.append($0) }
        }
        return try nextRefreshReply().get()
    }

    public func signOut(accessToken: String) async throws(AuthFailure) {
        signOutTokens.append(accessToken)
        if let signOutFailure { throw signOutFailure }
    }

    private func nextRefreshReply() -> Result<Session, AuthFailure> {
        if refreshReplies.count > 1 { return refreshReplies.removeFirst() }
        return refreshReplies.first ?? .failure(.unreachable(message: "no refresh reply was set"))
    }
}
