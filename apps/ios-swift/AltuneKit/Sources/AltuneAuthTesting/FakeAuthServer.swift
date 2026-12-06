import AltuneAuth
import Foundation

public actor FakeAuthServer: AuthServer {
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
    private var autoRelease: Task<Void, Never>?
    private let waitList = WaitList()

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

    private func nextRefreshReply() -> Result<Session, AuthFailure> {
        if refreshReplies.count > 1 { return refreshReplies.removeFirst() }
        return refreshReplies.first ?? .failure(.unreachable(message: "no refresh reply was set"))
    }
}
