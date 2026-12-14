import AltuneAuth
import AltuneAuthTesting
import Foundation
import Testing

@testable import Altune

@MainActor
struct AuthAccountTests {
    private let user = AuthUser(id: "user-1", email: "listener@altune.test")
    private let now = Date(timeIntervalSince1970: 1_800_000_000)
    private let server = FakeAuthServer()
    private let store = InMemorySessionStore()
    private let verifiers = InMemoryVerifierStore()
    private let authenticator = ScriptedWebAuthenticator()

    private static let recoveryLink =
        "altune-native://auth/recovery?token_hash=hash-1&type=recovery"
    private static let goodPassword = NewPasswordDraft(
        password: "Passw0rd!x", confirm: "Passw0rd!x")

    private var session: Session {
        Session(
            accessToken: "access",
            refreshToken: "refresh",
            expiresAt: now.addingTimeInterval(3600),
            user: user
        )
    }

    private func makeModel() -> AuthModel {
        let service = AuthService(
            server: server,
            store: store,
            clock: ManualWallClock(start: now),
            verifiers: verifiers,
            linkHost: AppConfig.authLinkHost
        )
        return AuthModel(
            service: service,
            authenticator: authenticator
        )
    }

    private func url(_ text: String) throws -> URL {
        try #require(URL(string: text))
    }

    @Test("a sign-up that needs confirming says to check email, with a link back to this app")
    func signUpAwaitsConfirmation() async {
        await server.replyToSignUp(with: .success(.awaitingConfirmation))
        let model = makeModel()

        let result = await model.signUp(
            SignUpDraft(email: " new@altune.test ", password: "Passw0rd!x", confirm: "Passw0rd!x"))

        #expect(result == .checkEmail)
        let call = await server.signUps.first
        #expect(call?.email == "new@altune.test")
        #expect(call?.redirectTo == "altune-native://auth/confirm")
        #expect(await verifiers.verifier != nil)
    }

    @Test("an address that already has an account gets the same words as any other failure")
    func signUpAlreadyRegistered() async {
        await server.replyToSignUp(with: .success(.alreadyRegistered))
        let model = makeModel()

        let result = await model.signUp(
            SignUpDraft(email: "new@altune.test", password: "Passw0rd!x", confirm: "Passw0rd!x"))

        #expect(result == .failed(message: "Couldn't create your account. Please try again."))
    }

    @Test("a weak password is worded with the requirements")
    func signUpWeakPassword() async {
        await server.replyToSignUp(with: .failure(.weakPassword(message: "too short")))
        let model = makeModel()

        let result = await model.signUp(
            SignUpDraft(email: "new@altune.test", password: "a", confirm: "a"))

        #expect(result == .failed(message: AuthFailure.weakPassword(message: "").userMessage))
    }

    @Test("a form that does not check out sends nothing")
    func signUpInvalidSendsNothing() async {
        let model = makeModel()

        _ = await model.signUp(SignUpDraft(email: "nope", password: "a", confirm: "b"))

        #expect(await server.signUps.isEmpty)
    }

    @Test("asking for a reset link names the recovery path of this app")
    func resetRequest() async {
        await server.replyToRecovery(with: .success(()))
        let model = makeModel()

        let result = await model.requestPasswordReset(RecoveryDraft(email: "a@altune.test"))

        #expect(result == .done)
        #expect(await server.recoveries.first?.redirectTo == "altune-native://auth/recovery")
    }

    @Test("a reset request the server cannot take keeps the form and says so")
    func resetRequestFails() async {
        await server.replyToRecovery(with: .failure(.unreachable(message: "offline")))
        let model = makeModel()

        let result = await model.requestPasswordReset(RecoveryDraft(email: "a@altune.test"))

        #expect(result == .failed(message: AuthFailure.unreachable(message: "").userMessage))
    }

    @Test("a recovery link signs in to choose a new password, and the new password ends that")
    func recoveryLinkThenNewPassword() async throws {
        await server.replyToVerify(with: .success(session))
        await server.replyToPasswordUpdate(with: .success(()))
        let model = makeModel()

        await model.handle(url: try url(Self.recoveryLink))
        await model.restore()

        #expect(model.phase == .signedIn(user))
        #expect(model.recoveryPending)
        #expect(model.linkFailure == nil)
        #expect(await server.verifications.map(\.tokenHash) == ["hash-1"])

        let result = await model.updatePassword(Self.goodPassword)

        #expect(result == .done)
        #expect(!model.recoveryPending)
        #expect(model.passwordNotice == nil)
        #expect(await server.passwordUpdates.map(\.password) == ["Passw0rd!x"])
        #expect(await server.signOutOthersTokens == ["access"])
    }

    @Test(
        "[app-shell.password-notice.dismiss] the person is told when other devices stay signed in"
    )
    func otherSessionsRemain() async throws {
        await server.replyToVerify(with: .success(session))
        await server.replyToPasswordUpdate(with: .success(()))
        await server.failSignOutOthers(with: .unreachable(message: "offline"))
        let model = makeModel()
        await model.handle(url: try url(Self.recoveryLink))

        let result = await model.updatePassword(Self.goodPassword)

        #expect(result == .done)
        #expect(model.passwordNotice?.contains("other devices") == true)
        model.dismissPasswordNotice()
        #expect(model.passwordNotice == nil)
    }

    @Test("a refused password change keeps the person on the form with words for it")
    func updateRefused() async throws {
        await server.replyToVerify(with: .success(session))
        await server.replyToPasswordUpdate(with: .failure(.weakPassword(message: "weak")))
        let model = makeModel()
        await model.handle(url: try url(Self.recoveryLink))

        let result = await model.updatePassword(Self.goodPassword)

        #expect(result == .failed(message: AuthFailure.weakPassword(message: "").userMessage))
        #expect(model.recoveryPending)
    }

    @Test("an expired link says so in our words, never the server's")
    func expiredLink() async throws {
        let model = makeModel()

        await model.handle(
            url: try url(
                "altune-native://auth/recovery?error_code=otp_expired&error_description=raw"))

        #expect(
            model.linkFailure
                == "This link has expired. Request a new one from the sign-in screen.")
        #expect(!model.recoveryPending)
        #expect(await server.verifications.isEmpty)
        model.dismissLinkFailure()
        #expect(model.linkFailure == nil)
    }

    @Test("a link the server refuses does not leave the app waiting for a new password")
    func refusedRecoveryLink() async throws {
        await server.replyToVerify(
            with: .failure(.refused(status: 403, code: "otp_expired", message: "x")))
        let model = makeModel()

        await model.handle(url: try url(Self.recoveryLink))

        #expect(!model.recoveryPending)
        #expect(model.linkFailure?.contains("expired or already been used") == true)
    }

    @Test("an email-confirm link signs the person in without asking for a new password")
    func confirmLink() async throws {
        await server.replyToVerify(with: .success(session))
        let model = makeModel()

        await model.handle(
            url: try url("altune-native://auth/confirm?token_hash=hash-2&type=signup"))
        await model.restore()

        #expect(model.phase == .signedIn(user))
        #expect(!model.recoveryPending)
        #expect(model.linkFailure == nil)
        #expect(await server.verifications.map(\.type) == [.signup])
    }

    @Test("links that are not this app's are ignored, the earlier app's scheme included")
    func foreignLinksAreIgnored() async throws {
        let model = makeModel()

        await model.handle(
            url: try url("https://altune.app/auth/recovery?token_hash=h&type=recovery"))
        await model.handle(url: try url("altune://auth/recovery?token_hash=h&type=recovery"))

        #expect(model.linkFailure == nil)
        #expect(await server.verifications.isEmpty)
    }

    @Test("an email link does not replace the session of whoever is signed in")
    func emailLinkWhileSignedIn() async throws {
        try await store.save(session)
        let model = makeModel()
        await model.restore()

        await model.handle(url: try url(Self.recoveryLink))

        #expect(!model.recoveryPending)
        #expect(model.linkFailure != nil)
        #expect(await server.verifications.isEmpty)
    }

    @Test("the same link delivered twice is spent once")
    func linkDeliveredTwice() async throws {
        await server.replyToVerify(with: .success(session))
        let model = makeModel()

        await model.handle(url: try url(Self.recoveryLink))
        await model.handle(url: try url(Self.recoveryLink))

        #expect(await server.verifications.count == 1)
        #expect(model.recoveryPending)
    }

}

extension AuthAccountTests {
    @Test("Google sign-in opens the server's address and spends the code that comes back")
    func googleSignsIn() async throws {
        await server.replyToExchange(with: .success(session))
        authenticator.script = .returns(try url("altune-native://auth/callback?code=google-code"))
        let model = makeModel()

        let result = await model.continueWithGoogle()
        await model.restore()

        #expect(result == .done)
        #expect(authenticator.requests.count == 1)
        #expect(await server.exchanges.map(\.code) == ["google-code"])
        #expect(await server.exchanges.first?.verifier.isEmpty == false)
        #expect(await verifiers.verifier == nil)
        #expect(model.phase == .signedIn(user))
        #expect(!model.recoveryPending)
    }

    @Test("closing the Google sheet is not an error")
    func googleCancelled() async {
        authenticator.script = .cancelled
        let model = makeModel()

        let result = await model.continueWithGoogle()

        #expect(result == .done)
        #expect(await server.exchanges.isEmpty)
    }

    @Test("a Google sheet that cannot open says so in our words")
    func googleCannotOpen() async {
        authenticator.script = .fails
        let model = makeModel()

        let result = await model.continueWithGoogle()

        let words = "Couldn't sign in with that provider. Please try again."
        #expect(result == .failed(message: words))
    }

    @Test("a Google code the server refuses says so inline")
    func googleRefused() async throws {
        await server.replyToExchange(
            with: .failure(.refused(status: 400, code: "bad_code", message: "x")))
        authenticator.script = .returns(try url("altune-native://auth/callback?code=spent"))
        let model = makeModel()

        let result = await model.continueWithGoogle()

        guard case .failed(let message) = result else {
            Issue.record("expected a failure, got \(result)")
            return
        }
        #expect(message.contains("expired or already been used"))
        #expect(model.linkFailure == nil)
    }

    @Test("a Google reply with an error in it is worded by its code")
    func googleErrorCallback() async throws {
        authenticator.script = .returns(
            try url("altune-native://auth/callback?error_code=signup_disabled"))
        let model = makeModel()

        let result = await model.continueWithGoogle()

        #expect(result == .failed(message: "Sign-ups are closed right now."))
    }

    @Test("the app's URL scheme is registered in the app, apart from the earlier app's")
    func schemeIsRegistered() throws {
        let types = try #require(
            Bundle.main.object(forInfoDictionaryKey: "CFBundleURLTypes") as? [[String: Any]])
        let schemes = types.flatMap { $0["CFBundleURLSchemes"] as? [String] ?? [] }

        #expect(schemes.contains(AppConfig.authLinkScheme))
        #expect(!schemes.contains("altune"))
        #expect(
            AppConfig.authLinkHost.redirectURL(for: .confirm) == "altune-native://auth/confirm")
    }
}

@MainActor
struct FormSubmissionTests {
    @Test("a failure is kept until the next try, and a second tap while sending does nothing")
    func runsOnceAtATime() async {
        let submission = FormSubmission()
        var runs = 0

        await submission.run {
            runs += 1
            return .failed(message: "no")
        }

        #expect(submission.failure == "no")
        #expect(!submission.isSubmitting)

        await submission.run {
            runs += 1
            return .done
        }

        #expect(submission.failure == nil)
        #expect(runs == 2)
    }

    @Test("while a request is out the form is submitting and refuses another")
    func refusesWhileSubmitting() async {
        let submission = FormSubmission()
        var inner = 0

        await submission.run {
            await submission.run {
                inner += 1
                return .done
            }
            return .done
        }

        #expect(inner == 0)
        #expect(submission.state == .idle)
    }
}
