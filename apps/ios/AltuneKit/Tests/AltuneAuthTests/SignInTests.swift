import AltuneAuth
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct SignInTests {
    private let request = SignInDraft(email: "u1@altune.test", password: "secret").request()

    private func submit(_ rig: Rig) async throws(AuthFailure) -> Session {
        guard let request else { throw .cancelled }
        return try await rig.service.signIn(request)
    }

    @Test("a good sign-in returns the session, keeps it and announces it")
    func signsIn() async throws {
        let rig = Rig()
        let session = Fixtures.session()
        await rig.server.replyToSignIn(with: .success(session))
        let events = await rig.service.events()

        let returned = try await submit(rig)

        #expect(returned == session)
        #expect(await rig.storedSession() == session)
        #expect(await rig.server.signInEmails == ["u1@altune.test"])
        #expect(try await events.firstEvent() == .signedIn(session))
    }

    @Test("a good sign-in arms the renewal 90 seconds before the token expires")
    func armsRenewal() async throws {
        let rig = Rig()
        await rig.server.replyToSignIn(with: .success(Fixtures.session()))

        _ = try await submit(rig)

        try await rig.clock.waitForSleepers(1)
        let expected = Fixtures.start.addingTimeInterval(
            Fixtures.hourSeconds - Fixtures.renewalMarginSeconds)
        #expect(rig.clock.pendingDeadlines == [expected])
    }

    @Test("a refused password keeps nothing and says what the server said")
    func refusedPassword() async throws {
        let rig = Rig()
        let refusal = Fixtures.refused(400, code: "invalid_credentials")
        await rig.server.replyToSignIn(with: .failure(refusal))

        let failure = await #expect(throws: AuthFailure.self) { try await submit(rig) }

        #expect(failure == refusal)
        #expect(await rig.storedSession() == nil)
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test("an unreachable server is reported as unreachable")
    func unreachable() async {
        let rig = Rig()
        await rig.server.replyToSignIn(with: .failure(.unreachable(message: "offline")))

        let failure = await #expect(throws: AuthFailure.self) { try await submit(rig) }

        #expect(failure == .unreachable(message: "offline"))
    }

    @Test("a weak password is reported as such so the form can say so")
    func weakPassword() async {
        let rig = Rig()
        await rig.server.replyToSignIn(with: .failure(.weakPassword(message: "too short")))

        let failure = await #expect(throws: AuthFailure.self) { try await submit(rig) }

        #expect(failure == .weakPassword(message: "too short"))
    }

    @Test("a session the device cannot save is a failure, not a silent sign-in")
    func storeCannotSave() async {
        let rig = Rig()
        await rig.server.replyToSignIn(with: .success(Fixtures.session()))
        await rig.store.failSaves(with: .unavailable(message: "keychain locked"))

        let failure = await #expect(throws: AuthFailure.self) { try await submit(rig) }

        #expect(failure == .storage(message: "keychain locked"))
        #expect(rig.clock.pendingDeadlines.isEmpty)
    }
}
