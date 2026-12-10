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
            let service = AuthService(
                server: FakeAuthServer(acceptingAccountRequestsWith: session(now: clock.now())),
                store: store,
                clock: clock,
                verifiers: InMemoryVerifierStore(),
                linkHost: AppConfig.authLinkHost
            )
            return AuthModel(service: service, authenticator: ScriptedWebAuthenticator())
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
