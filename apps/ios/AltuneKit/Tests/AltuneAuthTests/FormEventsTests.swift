import AltuneAuth
import AltuneAuthTesting
import AltuneStrings
import AltuneTelemetry
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct SignUpEventsTests {
    private let draft = SignUpDraft(email: "new@altune.test", password: "Pw1!", confirm: "Pw1!")

    private func submit(_ rig: Rig) async -> SignUpFormResult {
        let journey = rig.events.begin(
            { ClientEvent.beginSignupSubmitted(env: $0) }, clock: rig.clock)
        return await rig.flows.signUp(draft, journey: journey)
    }

    @Test("a sign-up that waits for confirmation reports the mail and the notice")
    func awaitsConfirmation() async {
        let rig = Rig()
        await rig.server.replyToSignUp(with: .success(.awaitingConfirmation))

        let result = await submit(rig)

        #expect(result == .checkEmail)
        #expect(
            rig.events.types
                == [.signupSubmitted, .mailRequestSent, .mailHandoffReported, .signupResult])
        #expect(rig.events.payloadValue(.mailHandoffReported, "accepted") == .bool(true))
        #expect(rig.events.payloadValue(.signupResult, "signup_request_ms") != nil)
        #expect(rig.events.payloadValue(.signupResult, "validate_form_ms") != nil)
    }

    @Test("a sign-up that signs the person in is a result too")
    func signedIn() async {
        let rig = Rig()
        await rig.server.replyToSignUp(with: .success(.signedIn(Fixtures.session())))

        #expect(await submit(rig) == .signedIn)
        #expect(rig.events.types.last == .signupResult)
    }

    @Test("a refused sign-up says the mail was not accepted and shows a failure, not a result")
    func refused() async {
        let rig = Rig()
        await rig.server.replyToSignUp(with: .failure(Fixtures.refused(500)))

        let result = await submit(rig)

        guard case .failed = result else {
            Issue.record("expected a failure, got \(result)")
            return
        }
        #expect(rig.events.payloadValue(.mailHandoffReported, "accepted") == .bool(false))
        #expect(rig.events.payloadValue(.failureShown, "area") == .string("signup"))
        #expect(rig.events.payloadValue(.failureShown, "cause") == .string("server"))
        #expect(rig.events.events(.signupResult).isEmpty)
    }

    @Test("an address that is already taken shows the generic failure and no result")
    func alreadyRegistered() async {
        let rig = Rig()
        await rig.server.replyToSignUp(with: .success(.alreadyRegistered))

        let result = await submit(rig)

        #expect(result == .failed(message: AccountAction.signUp.failureMessage))
        #expect(rig.events.payloadValue(.failureShown, "cause") == .string("other"))
        #expect(rig.events.payloadValue(.failureShown, "reason_matches_cause") == .bool(true))
        #expect(rig.events.events(.signupResult).isEmpty)
    }

    @Test("a weak password the server explains gives the screen one line per reason")
    func weakPasswordReasons() async {
        let rig = Rig()
        await rig.server.replyToSignUp(
            with: .failure(.weakPassword(message: "x", reasons: ["length", "novel"])))

        let result = await submit(rig)

        #expect(
            result
                == .failed(
                    message: [
                        Strings.Account.WeakPassword.title,
                        Strings.Account.WeakPassword.Length.body,
                        Strings.Account.WeakPassword.Unknown.body(code: "novel"),
                    ].joined(separator: "\n")))
    }
}

@Suite(.timeLimit(.minutes(1)))
struct RecoveryEventsTests {
    private let recovery = RecoveryDraft(email: "u1@altune.test")
    private let newPassword = NewPasswordDraft(password: "NewPw1!", confirm: "NewPw1!")

    private func request(_ rig: Rig) async -> AccountFormResult {
        let journey = rig.events.begin(
            { ClientEvent.beginRecoverSubmitted(env: $0) }, clock: rig.clock)
        return await rig.flows.requestPasswordReset(recovery, journey: journey)
    }

    private func choose(_ rig: Rig) async -> PasswordFormResult {
        let journey = rig.events.begin(
            { ClientEvent.beginPasswordSubmitted(env: $0) }, clock: rig.clock)
        return await rig.flows.updatePassword(newPassword, journey: journey)
    }

    @Test("a reset request reports the mail and the check-your-email notice")
    func requested() async {
        let rig = Rig()
        await rig.server.replyToRecovery(with: .success(()))

        #expect(await request(rig) == .done)

        #expect(
            rig.events.types
                == [
                    .recoverSubmitted, .mailRequestSent, .mailHandoffReported,
                    .checkEmailNoticeShown,
                ]
        )
        #expect(rig.events.payloadValue(.mailHandoffReported, "accepted") == .bool(true))
        #expect(rig.events.payloadValue(.checkEmailNoticeShown, "recover_request_ms") != nil)
    }

    @Test("a refused reset request shows a recover failure and no notice")
    func requestRefused() async {
        let rig = Rig()
        await rig.server.replyToRecovery(with: .failure(.unreachable(message: "offline")))

        _ = await request(rig)

        #expect(rig.events.payloadValue(.failureShown, "area") == .string("recover"))
        #expect(rig.events.payloadValue(.failureShown, "cause") == .string("network"))
        #expect(rig.events.payloadValue(.mailHandoffReported, "accepted") == .bool(false))
        #expect(rig.events.events(.checkEmailNoticeShown).isEmpty)
    }

    @Test("a new password signs in on the reset journey and reports the other sessions ended")
    func passwordChosen() async {
        let rig = Rig(stored: Fixtures.session())
        await rig.server.replyToPasswordUpdate(with: .success(()))

        #expect(await choose(rig) == .updated)

        #expect(
            rig.events.types == [
                .passwordSubmitted, .passwordUpdated, .othersRevokeFinished, .sessionEstablished,
            ])
        #expect(rig.events.payloadValue(.othersRevokeFinished, "others_revoked") == .bool(true))
        #expect(rig.events.payloadValue(.sessionEstablished, "update_request_ms") != nil)
    }

    @Test("when the other sessions cannot be ended after the retry it says so")
    func othersRemain() async {
        let rig = Rig(stored: Fixtures.session())
        await rig.server.replyToPasswordUpdate(with: .success(()))
        await rig.server.failSignOutOthers(with: Fixtures.refused(500))

        #expect(await choose(rig) == .updatedOtherSessionsRemain)

        #expect(rig.events.payloadValue(.othersRevokeFinished, "others_revoked") == .bool(false))
        #expect(await rig.server.signOutOthersTokens.count == 2)
    }

    @Test("a refused new password reports a recover failure and never says it was updated")
    func passwordRefused() async {
        let rig = Rig(stored: Fixtures.session())
        await rig.server.replyToPasswordUpdate(with: .failure(.weakPassword(message: "weak")))

        _ = await choose(rig)

        #expect(rig.events.types == [.passwordSubmitted, .failureShown])
        #expect(rig.events.payloadValue(.failureShown, "area") == .string("recover"))
    }
}

@Suite(.timeLimit(.minutes(1)))
struct SignOutEventsTests {
    @Test("a confirmed sign-out ends the screen and finished events on one id")
    func signedOut() async throws {
        let rig = Rig(stored: Fixtures.session())
        let confirmed = rig.events.begin(
            { ClientEvent.beginSignoutConfirmed(env: $0) }, clock: rig.clock)

        try await rig.flows.signOut(journey: confirmed)

        #expect(rig.events.types == [.signoutConfirmed, .signoutFinished, .signedOutScreenShown])
        #expect(Set(rig.events.events.compactMap(\.correlationID)).count == 1)
        #expect(rig.events.payloadValue(.signoutFinished, "signed_out") == .bool(true))
        #expect(rig.events.payloadValue(.signedOutScreenShown, "server_logout_ms") != nil)
        #expect(rig.events.payloadValue(.signedOutScreenShown, "clear_local_data_ms") != nil)
    }

    @Test("a sign-out nobody began a journey for still sends signout_confirmed")
    func beginsItsOwn() async throws {
        let rig = Rig(stored: Fixtures.session())

        try await rig.flows.signOut(journey: nil)

        #expect(rig.events.types.first == .signoutConfirmed)
        #expect(rig.events.types.contains(.signoutFinished))
    }

    @Test("the sign-out events are flushed while the person is still signed in")
    func flushedBeforeTheSessionEnds() async throws {
        let rig = Rig(stored: Fixtures.session())
        let seen = FlushSnapshot()
        rig.events.onFlush { [events = rig.events, service = rig.service] in
            let session = await service.currentSession()
            var signedIn = false
            if case .signedIn = session { signedIn = true }
            seen.take(types: events.types, signedIn: signedIn)
        }

        try await rig.flows.signOut(journey: nil)

        #expect(seen.types == [.signoutConfirmed, .signoutFinished])
        #expect(seen.signedIn == true)
        #expect(await rig.storedSession() == nil)
    }

    @Test("a sign-out signs out anyway when the outbox cannot be flushed in time")
    func signsOutWhenTheFlushHangs() async throws {
        let rig = Rig(stored: Fixtures.session())
        rig.events.onFlush { try? await Task.sleep(for: .seconds(3600)) }

        try await rig.flows.signOut(journey: nil)

        #expect(await rig.storedSession() == nil)
        #expect(rig.events.types.contains(.signoutFinished))
    }

    @Test("a sign-out the server could not do is finished as not signed out and still thrown")
    func failed() async throws {
        let rig = Rig(stored: Fixtures.session())
        await rig.server.failSignOut(with: Fixtures.refused(500))

        await #expect(throws: AuthFailure.self) { try await rig.flows.signOut(journey: nil) }

        #expect(rig.events.payloadValue(.signoutFinished, "signed_out") == .bool(false))
        #expect(rig.events.events(.signedOutScreenShown).isEmpty)
    }
}
