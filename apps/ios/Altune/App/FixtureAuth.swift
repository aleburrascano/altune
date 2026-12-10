#if DEBUG
    import AltuneAuth
    import AltuneAuthTesting
    import AltuneShared
    import Foundation

    enum FixtureAuth {
        static let email = "listener@altune.test"
        private static let sessionLifetime: TimeInterval = 365 * 24 * 60 * 60

        @MainActor
        static func makeModel(signedIn: Bool) -> AuthModel {
            let clock = SystemWallClock()
            let store = InMemorySessionStore(holding: signedIn ? session(now: clock.now()) : nil)
            let service = AuthService(server: FakeAuthServer(), store: store, clock: clock)
            return AuthModel(service: service)
        }

        private static func session(now: Date) -> Session {
            Session(
                accessToken: "fixture-access",
                refreshToken: "fixture-refresh",
                expiresAt: now.addingTimeInterval(sessionLifetime),
                user: AuthUser(id: "fixture-user", email: email)
            )
        }
    }
#endif
