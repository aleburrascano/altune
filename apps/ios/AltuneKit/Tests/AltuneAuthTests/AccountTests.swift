import AltuneAuth
import AltuneAuthTesting
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct AccountTests {
    private let signUp = SignUpDraft(email: "new@altune.test", password: "Pw1!", confirm: "Pw1!")
    private let recovery = RecoveryDraft(email: "u1@altune.test")
    private let newPassword = NewPasswordDraft(password: "NewPw1!", confirm: "NewPw1!")

    private func signUpRequest() throws -> SignUpRequest {
        try #require(signUp.request())
    }

    private func newPasswordRequest() throws -> NewPasswordRequest {
        try #require(newPassword.request())
    }

    @Test("a sign-up that needs a confirmation keeps no session and sends a challenge")
    func signUpAwaitsConfirmation() async throws {
        let rig = Rig()
        await rig.server.replyToSignUp(with: .success(.awaitingConfirmation))

        let outcome = try await rig.service.signUp(signUpRequest())

        #expect(outcome == .awaitingConfirmation)
        #expect(await rig.storedSession() == nil)
        let call = try #require(await rig.server.signUps.first)
        #expect(call.email == "new@altune.test")
        #expect(call.password == "Pw1!")
        #expect(call.redirectTo == "altune://auth/confirm")
        let verifier = try #require(await rig.verifiers.verifier)
        #expect(call.challenge == PkcePair.challenge(for: verifier, hashing: Fixtures.sha256))
    }

    @Test("a sign-up that signs straight in keeps the session, arms renewal and announces it")
    func signUpSignsIn() async throws {
        let rig = Rig()
        let session = Fixtures.session("new")
        await rig.server.replyToSignUp(with: .success(.signedIn(session)))
        let events = await rig.service.events()

        let outcome = try await rig.service.signUp(signUpRequest())

        #expect(outcome == .signedIn(session))
        #expect(await rig.storedSession() == session)
        #expect(try await events.firstEvent() == .signedIn(session))
        try await rig.clock.waitForSleepers(1)
    }

    @Test("an address that already has an account is reported as such, signed in nowhere")
    func signUpAlreadyRegistered() async throws {
        let rig = Rig()
        await rig.server.replyToSignUp(with: .success(.alreadyRegistered))

        let outcome = try await rig.service.signUp(signUpRequest())

        #expect(outcome == .alreadyRegistered)
        #expect(await rig.storedSession() == nil)
    }

    @Test("a refused sign-up is worded for sign-up, and a closed sign-up says so")
    func signUpRefused() async throws {
        let rig = Rig()
        let closedReply = Fixtures.refused(422, code: "signup_disabled")
        await rig.server.replyToSignUp(with: .failure(closedReply))

        let closed = await #expect(throws: AuthFailure.self) {
            try await rig.service.signUp(signUpRequest())
        }
        let existsReply = Fixtures.refused(422, code: "user_already_exists")
        await rig.server.replyToSignUp(with: .failure(existsReply))
        let exists = await #expect(throws: AuthFailure.self) {
            try await rig.service.signUp(signUpRequest())
        }

        #expect(closed?.userMessage(for: .signUp) == "Sign-ups are closed right now.")
        #expect(exists?.userMessage(for: .signUp) == AccountAction.signUp.failureMessage)
    }

    @Test("a sign-up the device cannot hold a verifier for is not sent")
    func signUpWithoutVerifierStorage() async throws {
        let rig = Rig()
        await rig.verifiers.failSaves(with: .unavailable(message: "keychain locked"))

        let failure = await #expect(throws: AuthFailure.self) {
            try await rig.service.signUp(signUpRequest())
        }

        #expect(failure == .storage(message: "keychain locked"))
        #expect(await rig.server.signUps.isEmpty)
    }

    @Test("a password reset sends the email, a challenge and the recovery redirect")
    func recoverySent() async throws {
        let rig = Rig()
        await rig.server.replyToRecovery(with: .success(()))

        try await rig.service.requestPasswordReset(#require(recovery.request()))

        let call = try #require(await rig.server.recoveries.first)
        #expect(call.email == "u1@altune.test")
        #expect(call.redirectTo == "altune://auth/recovery")
        let verifier = try #require(await rig.verifiers.verifier)
        #expect(call.challenge == PkcePair.challenge(for: verifier, hashing: Fixtures.sha256))
    }

    @Test("a refused password reset is worded for it, and a rate limit says to wait")
    func recoveryRefused() async throws {
        let rig = Rig()
        await rig.server.replyToRecovery(with: .failure(Fixtures.refused(400)))
        let request = try #require(recovery.request())

        let refused = await #expect(throws: AuthFailure.self) {
            try await rig.service.requestPasswordReset(request)
        }
        let limitReply = Fixtures.refused(429, code: "over_email_send_rate_limit")
        await rig.server.replyToRecovery(with: .failure(limitReply))
        let limited = await #expect(throws: AuthFailure.self) {
            try await rig.service.requestPasswordReset(request)
        }

        #expect(refused?.userMessage(for: .recover) == AccountAction.recover.failureMessage)
        #expect(limited?.userMessage(for: .recover).contains("Too many attempts") == true)
    }

    @Test("a new password goes with the signed-in token, then the other sessions end")
    func updatesPassword() async throws {
        let session = Fixtures.session()
        let rig = Rig(stored: session)
        await rig.server.replyToPasswordUpdate(with: .success(()))

        let outcome = try await rig.service.updatePassword(newPasswordRequest())

        #expect(outcome == .updated)
        #expect(
            await rig.server.passwordUpdates
                == [PasswordUpdateCall(password: "NewPw1!", accessToken: session.accessToken)])
        #expect(await rig.server.signOutOthersTokens == [session.accessToken])
        #expect(await rig.storedSession() == session)
    }

    @Test("other sessions that cannot be ended are reported after one more try")
    func othersRemain() async throws {
        let rig = Rig(stored: Fixtures.session())
        await rig.server.replyToPasswordUpdate(with: .success(()))
        await rig.server.failSignOutOthers(with: .unreachable(message: "offline"))

        let outcome = try await rig.service.updatePassword(newPasswordRequest())

        #expect(outcome == .updatedOtherSessionsRemain)
        #expect(await rig.server.signOutOthersTokens.count == 2)
    }

    @Test("a refused password change ends nothing and is worded for it, a weak one with the hint")
    func updateRefused() async throws {
        let rig = Rig(stored: Fixtures.session())
        let weak = AuthFailure.weakPassword(message: "server words")
        await rig.server.replyToPasswordUpdate(with: .failure(weak))

        let failure = await #expect(throws: AuthFailure.self) {
            try await rig.service.updatePassword(newPasswordRequest())
        }

        let message = failure?.userMessage(for: .updatePassword)
        #expect(message?.contains("Choose a stronger password.") == true)
        #expect(weak.userMessage == message)
        #expect(weak.userMessage.contains("server words") == false)
        #expect(await rig.server.signOutOthersTokens.isEmpty)
    }

    @Test("no one signed in cannot change a password")
    func updateSignedOut() async throws {
        let rig = Rig()

        let failure = await #expect(throws: AuthFailure.self) {
            try await rig.service.updatePassword(newPasswordRequest())
        }

        let expected = AccountAction.updatePassword.failureMessage
        #expect(failure?.userMessage(for: .updatePassword) == expected)
        #expect(await rig.server.passwordUpdates.isEmpty)
    }

    @Test("the Google address carries the challenge, the provider and the callback redirect")
    func googleURL() async throws {
        let rig = Rig()

        let url = try await rig.service.googleSignInURL()

        let items = URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems ?? []
        let query = Dictionary(uniqueKeysWithValues: items.map { ($0.name, $0.value ?? "") })
        let verifier = try #require(await rig.verifiers.verifier)
        #expect(query["provider"] == "google")
        #expect(query["redirect_to"] == "altune://auth/callback")
        let challenge = PkcePair.challenge(for: verifier, hashing: Fixtures.sha256)
        #expect(query["code_challenge"] == challenge)
        #expect(query["code_challenge_method"] == "S256")
    }

    @Test("a custom scheme names the redirects")
    func customScheme() async throws {
        let server = FakeAuthServer()
        let service = AuthService(
            server: server,
            store: InMemorySessionStore(),
            clock: ManualWallClock(start: Fixtures.start),
            verifiers: InMemoryVerifierStore(),
            linkHost: AuthLinkHost(scheme: "altunebeta"),
            digest: Fixtures.sha256
        )
        await server.replyToRecovery(with: .success(()))

        try await service.requestPasswordReset(#require(recovery.request()))

        #expect(await server.recoveries.first?.redirectTo == "altunebeta://auth/recovery")
    }
}
