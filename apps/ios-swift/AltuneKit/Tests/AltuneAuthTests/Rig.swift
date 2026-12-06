import AltuneAuth
import AltuneAuthTesting
import Foundation

enum Fixtures {
    static let start = Date(timeIntervalSince1970: 1_800_000_000)
    static let hourSeconds: TimeInterval = 3600
    static let renewalMarginSeconds: TimeInterval = 90
    static let retrySeconds: TimeInterval = 30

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

    init(stored: Session? = nil) {
        server = FakeAuthServer()
        store = InMemorySessionStore(holding: stored)
        clock = ManualWallClock(start: Fixtures.start)
        service = AuthService(server: server, store: store, clock: clock)
    }

    func storedSession() async -> Session? {
        try? await store.load()
    }
}

extension AsyncStream where Element == AuthEvent {
    func firstEvent() async -> AuthEvent? {
        var iterator = makeAsyncIterator()
        return await iterator.next()
    }
}
