import AltuneAuth
import AltuneAuthTesting
import Foundation
import Testing

@testable import Altune

@MainActor
struct RecoveryWindowTests {
    private let user = AuthUser(id: "user-1", email: "listener@altune.test")
    private let start = Date(timeIntervalSince1970: 1_800_000_000)
    private let clock: ManualWallClock
    private let server = FakeAuthServer()

    private static let link = "altune-native://auth/recovery?token_hash=hash-1&type=recovery"

    init() {
        clock = ManualWallClock(start: start)
    }

    private var session: Session {
        Session(
            accessToken: "access", refreshToken: "refresh",
            expiresAt: start.addingTimeInterval(3600), user: user)
    }

    private func openedModel() async throws -> AuthModel {
        await server.replyToVerify(with: .success(session))
        await server.replyToPasswordUpdate(with: .success(()))
        let service = AuthService(
            server: server, store: InMemorySessionStore(), clock: clock,
            verifiers: InMemoryVerifierStore(), linkHost: AppConfig.authLinkHost)
        let model = AuthModel(
            service: service, linkHost: AppConfig.authLinkHost,
            authenticator: ScriptedWebAuthenticator(), clock: clock)
        await model.handle(url: try #require(URL(string: Self.link)))
        await model.restore()
        return model
    }

    @Test("a reset link is usable for five minutes after it opened, and not a moment longer")
    func closes() async throws {
        let model = try await openedModel()

        let window = try #require(model.recoveryWindow)
        #expect(window.isOpen(by: clock))
        clock.advance(by: 299.999)
        #expect(window.isOpen(by: clock))
        clock.advance(by: 0.001)
        #expect(!window.isOpen(by: clock))
    }

    @Test("the window goes with the link once the password is changed")
    func ends() async throws {
        let model = try await openedModel()
        #expect(model.recoveryWindow != nil)

        let draft = NewPasswordDraft(password: "Passw0rd!x", confirm: "Passw0rd!x")
        _ = await model.updatePassword(draft)

        #expect(model.recoveryWindow == nil)
    }
}
