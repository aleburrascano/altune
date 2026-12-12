import AltuneAuth
import AltuneAuthTesting
import Foundation

enum Fixtures {
    static let start = Date(timeIntervalSince1970: 1_800_000_000)
    static let hourSeconds: TimeInterval = 3600
    static let renewalMarginSeconds: TimeInterval = 90
    static let retrySeconds: TimeInterval = 30
    static let sha256 = HandWrittenSha256()

    static func session(
        _ id: String = "u1",
        lifetimeSeconds: TimeInterval = hourSeconds
    ) -> Session {
        Session(
            accessToken: "access-\(id)",
            refreshToken: "refresh-\(id)",
            expiresAt: start.addingTimeInterval(lifetimeSeconds),
            user: AuthUser(id: id, email: "\(id)@altune.test")
        )
    }

    static func refused(_ status: Int, code: String? = nil) -> AuthFailure {
        .refused(status: status, code: code, message: "refused with \(status)")
    }
}

struct Rig {
    let service: AuthService
    let server: FakeAuthServer
    let store: InMemorySessionStore
    let clock: ManualWallClock
    let verifiers: InMemoryVerifierStore

    let events = EventRecorder()

    init(stored: Session? = nil, verifier: String? = nil) {
        server = FakeAuthServer()
        store = InMemorySessionStore(holding: stored)
        clock = ManualWallClock(start: Fixtures.start)
        verifiers = InMemoryVerifierStore(holding: verifier)
        service = AuthService(
            server: server,
            store: store,
            clock: clock,
            verifiers: verifiers,
            linkHost: .altune,
            digest: Fixtures.sha256,
            telemetry: events.telemetry(clock: clock)
        )
    }

    var flows: AccountFlows {
        AccountFlows(service: service)
    }

    func storedSession() async -> Session? {
        try? await store.load()
    }
}

extension AsyncStream where Element == AuthEvent {
    func firstEvent() async throws -> AuthEvent? {
        let timeout = Duration.seconds(5)
        return try await withThrowingTaskGroup(of: AuthEvent?.self) { group in
            group.addTask {
                var iterator = self.makeAsyncIterator()
                return await iterator.next()
            }
            group.addTask {
                try await Task.sleep(for: timeout)
                throw WaitTimedOut(what: "an auth event", timeout: timeout)
            }
            defer { group.cancelAll() }
            guard let first = try await group.next() else { return nil }
            return first
        }
    }
}
