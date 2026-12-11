import AltuneAuth
import AltuneAuthTesting
import Foundation
import Testing

@testable import Altune

@MainActor
struct AuthModelTests {
    private let user = AuthUser(id: "user-1", email: "listener@altune.test")
    private let now = Date(timeIntervalSince1970: 1_800_000_000)
    private let server = FakeAuthServer()
    private let store = InMemorySessionStore()

    private var session: Session {
        Session(
            accessToken: "access",
            refreshToken: "refresh",
            expiresAt: now.addingTimeInterval(3600),
            user: user
        )
    }

    private func makeModel() -> AuthModel {
        let service = AuthService(server: server, store: store, clock: ManualWallClock(start: now))
        return AuthModel(service: service)
    }

    @Test("with no saved session the app starts on the sign-in screen")
    func startsSignedOut() async {
        let model = makeModel()

        await model.restore()

        #expect(model.phase == .signedOut)
    }

    @Test("a saved session restores the signed-in shell without asking the server")
    func restoresSavedSession() async throws {
        try await store.save(session)
        let model = makeModel()

        await model.restore()

        #expect(model.phase == .signedIn(user))
        #expect(await server.refreshTokens.isEmpty)
    }

    @Test("a keychain that cannot be read shows the retry screen, not the sign-in form")
    func unreadableKeychainOffersRetry() async {
        await store.failLoads(with: .unavailable(message: "locked"))
        let model = makeModel()

        await model.restore()

        guard case .unavailable = model.phase else {
            Issue.record("expected the unavailable phase, got \(model.phase)")
            return
        }
    }

    @Test("signing in with good credentials shows the shell and forgets the password")
    func signInSucceeds() async {
        await server.replyToSignIn(with: .success(session))
        let model = makeModel()
        model.draft = SignInDraft(email: " listener@altune.test ", password: "secret")

        await model.signIn()

        #expect(model.phase == .signedIn(user))
        #expect(model.draft.password.isEmpty)
        #expect(model.draft.email == " listener@altune.test ")
        #expect(model.submission == .idle)
        #expect(await server.signInEmails == ["listener@altune.test"])
    }

    @Test("a refused sign-in says why and keeps what the person typed")
    func signInRefused() async {
        await server.replyToSignIn(
            with: .failure(.refused(status: 400, code: "invalid_credentials", message: "no"))
        )
        let model = makeModel()
        await model.restore()
        model.draft = SignInDraft(email: "listener@altune.test", password: "wrong")

        await model.signIn()

        let expected = "That email and password don't match. Check them and try again."
        #expect(model.phase == .signedOut)
        #expect(model.draft == SignInDraft(email: "listener@altune.test", password: "wrong"))
        #expect(model.submission == .failed(message: expected))
    }

    @Test("an unreachable server says so and allows another try")
    func signInUnreachable() async {
        await server.replyToSignIn(with: .failure(.unreachable(message: "offline")))
        let model = makeModel()
        model.draft = SignInDraft(email: "listener@altune.test", password: "secret")

        await model.signIn()
        let afterFailure = model.submission
        await server.replyToSignIn(with: .success(session))
        await model.signIn()

        #expect(afterFailure == .failed(message: AuthFailure.unreachable(message: "").userMessage))
        #expect(model.phase == .signedIn(user))
    }

    @Test("an incomplete form sends nothing")
    func incompleteFormSendsNothing() async {
        let model = makeModel()
        model.draft = SignInDraft(email: "listener@altune.test", password: "")

        await model.signIn()

        #expect(await server.signInEmails.isEmpty)
        #expect(model.submission == .idle)
    }

    @Test("signing out returns to the sign-in screen")
    func signOutSucceeds() async throws {
        try await store.save(session)
        let model = makeModel()
        await model.restore()

        await model.signOut()

        #expect(model.phase == .signedOut)
        #expect(await server.signOutTokens == ["access"])
        #expect(try await store.load() == nil)
    }

    @Test("a failed sign-out stays signed in and says what happened")
    func signOutFails() async throws {
        try await store.save(session)
        await server.failSignOut(with: .unreachable(message: "offline"))
        let model = makeModel()
        await model.restore()

        await model.signOut()

        #expect(model.phase == .signedIn(user))
        #expect(
            model.signOutMessage
                == "Couldn't sign out. Can't reach the server. Check your connection and try again."
        )
    }
}
