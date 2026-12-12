import AltuneAuth
import AltuneAuthTesting
import AltuneTelemetry
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct SignInEventsTests {
    private let draft = SignInDraft(email: "u1@altune.test", password: "pw")

    private func submit(_ rig: Rig) async throws -> Session? {
        let journey = rig.events.begin(
            { ClientEvent.beginSigninSubmitted(env: $0) }, clock: rig.clock)
        return try await rig.flows.signIn(draft, journey: journey)
    }

    @Test("a sign-in that works ends session_established on the journey the tap began")
    func signedIn() async throws {
        let rig = Rig()
        await rig.server.replyToSignIn(with: .success(Fixtures.session()))

        let session = try await submit(rig)

        #expect(session == Fixtures.session())
        #expect(rig.events.types == [.signinSubmitted, .sessionEstablished])
        let ids = Set(rig.events.events.compactMap(\.correlationID))
        #expect(ids.count == 1)
        #expect(rig.events.payloadValue(.sessionEstablished, "token_request_ms") != nil)
        #expect(rig.events.payloadValue(.sessionEstablished, "persist_session_ms") != nil)
        #expect(rig.events.payloadValue(.sessionEstablished, "validate_form_ms") != nil)
        #expect(rig.events.payloadValue(.sessionEstablished, "elapsed_ms") != nil)
    }

    @Test("the signed-in person is made the owner before session_established is recorded")
    func ownerBeforeTheEnd() async throws {
        let rig = Rig()
        await rig.server.replyToSignIn(with: .success(Fixtures.session()))

        _ = try await submit(rig)

        #expect(
            rig.events.sequence
                == ["signinSubmitted", "owner:\(Fixtures.session().user.id)", "sessionEstablished"])
    }

    @Test("a wrong password shows the credentials wording and says it matches the cause")
    func wrongPassword() async throws {
        let rig = Rig()
        await rig.server.replyToSignIn(
            with: .failure(Fixtures.refused(400, code: "invalid_credentials")))

        await #expect(throws: AuthFailure.self) { _ = try await submit(rig) }

        #expect(rig.events.types == [.signinSubmitted, .failureShown])
        #expect(rig.events.payloadValue(.failureShown, "area") == .string("signin"))
        #expect(rig.events.payloadValue(.failureShown, "cause") == .string("invalid_credentials"))
        #expect(rig.events.payloadValue(.failureShown, "reason_matches_cause") == .bool(true))
    }

    @Test(
        "a failure that is not a wrong password is never reported as one",
        arguments: [
            (Fixtures.refused(429), "rate_limited"),
            (Fixtures.refused(500), "server"),
            (AuthFailure.unreachable(message: "offline"), "network"),
            (Fixtures.refused(400, code: "user_banned"), "locked_out"),
            (Fixtures.refused(400, code: "email_not_confirmed"), "other"),
        ]
    )
    func honestCause(failure: AuthFailure, cause: String) async {
        let rig = Rig()
        await rig.server.replyToSignIn(with: .failure(failure))

        _ = try? await submit(rig)

        #expect(rig.events.payloadValue(.failureShown, "cause") == .string(cause))
        #expect(rig.events.payloadValue(.failureShown, "reason_matches_cause") == .bool(true))
    }

    @Test("a sign-in nobody began a journey for begins its own and ends it")
    func ownJourney() async throws {
        let rig = Rig()
        await rig.server.replyToSignIn(with: .success(Fixtures.session()))

        _ = try await rig.flows.signIn(draft, journey: nil)

        #expect(rig.events.types == [.signinSubmitted, .sessionEstablished])
    }

    @Test("an incomplete form sends nothing past the tap and ends no journey")
    func incompleteForm() async throws {
        let rig = Rig()
        let journey = rig.events.begin(
            { ClientEvent.beginSigninSubmitted(env: $0) }, clock: rig.clock)

        let session = try await rig.flows.signIn(SignInDraft(), journey: journey)

        #expect(session == nil)
        #expect(rig.events.types == [.signinSubmitted])
    }
}

@Suite(.timeLimit(.minutes(1)))
struct SessionEventsTests {
    private func settle(_ rig: Rig, _ type: EventType) async throws {
        for _ in 0..<500 where rig.events.events(type).isEmpty {
            try await Task.sleep(for: .milliseconds(10))
        }
    }

    @Test("opening the app with a stored session resolves it as signed in")
    func resolvesSignedIn() async {
        let rig = Rig(stored: Fixtures.session())
        let flows = rig.flows
        let opened = flows.openApp()

        let read = await flows.resolveSession(opened)

        #expect(read == .signedIn(Fixtures.session()))
        #expect(rig.events.types == [.appOpened, .sessionResolved])
        #expect(rig.events.payloadValue(.sessionResolved, "signed_in") == .bool(true))
        #expect(rig.events.events.compactMap(\.correlationID).count == 2)
    }

    @Test("opening the app with nothing stored resolves it as signed out")
    func resolvesSignedOut() async {
        let rig = Rig()
        let flows = rig.flows

        _ = await flows.resolveSession(flows.openApp())

        #expect(rig.events.payloadValue(.sessionResolved, "signed_in") == .bool(false))
    }

    @Test("a stale session is renewed and the renewal is reported with what woke it")
    func renewalIsReported() async throws {
        let rig = Rig(stored: Fixtures.session(lifetimeSeconds: 60))
        await rig.server.replyToRefreshes(with: [.success(Fixtures.session("n"))])

        _ = await rig.service.currentSession()

        #expect(rig.events.types == [.refreshStarted, .refreshDone])
        #expect(rig.events.payloadValue(.refreshDone, "trigger") == .string("resume"))
        #expect(rig.events.payloadValue(.refreshDone, "refresh_request_ms") != nil)
        #expect(rig.events.payloadValue(.refreshDone, "persist_session_ms") != nil)
    }

    @Test("the timer that renews a session is named as the trigger")
    func timerTrigger() async throws {
        let rig = Rig(stored: Fixtures.session())
        await rig.server.replyToRefreshes(with: [.success(Fixtures.session("n"))])
        _ = await rig.service.currentSession()
        try await rig.clock.waitForSleepers(1)

        rig.clock.advance(by: Fixtures.hourSeconds)
        try await settle(rig, .refreshDone)

        #expect(rig.events.payloadValue(.refreshDone, "trigger") == .string("timer"))
    }

    @Test(
        "a renewal the server could not answer is transient and keeps the session",
        arguments: [
            Fixtures.refused(500), Fixtures.refused(429), AuthFailure.unreachable(message: "x"),
        ]
    )
    func transientFailure(failure: AuthFailure) async {
        let rig = Rig(stored: Fixtures.session(lifetimeSeconds: 60))
        await rig.server.replyToRefreshes(with: [.failure(failure)])

        _ = await rig.service.currentSession()

        #expect(rig.events.types == [.refreshStarted, .refreshFailed, .sessionState])
        #expect(rig.events.payloadValue(.refreshFailed, "transient_failure") == .bool(true))
        #expect(rig.events.payloadValue(.sessionState, "session_kept") == .bool(true))
    }

    @Test("a renewal the server refuses ends the session and says it was not kept")
    func refusal() async {
        let rig = Rig(stored: Fixtures.session(lifetimeSeconds: 60))
        await rig.server.replyToRefreshes(with: [.failure(Fixtures.refused(401))])

        _ = await rig.service.currentSession()

        #expect(rig.events.payloadValue(.refreshFailed, "transient_failure") == .bool(false))
        #expect(rig.events.payloadValue(.sessionState, "session_kept") == .bool(false))
    }

    @Test("the refresh and failure journeys carry their own ids")
    func journeyIDs() async {
        let rig = Rig(stored: Fixtures.session(lifetimeSeconds: 60))
        await rig.server.replyToRefreshes(with: [.failure(Fixtures.refused(500))])

        _ = await rig.service.currentSession()

        let started = rig.events.only(.refreshStarted)?.correlationID
        let failed = rig.events.only(.refreshFailed)?.correlationID
        let state = rig.events.only(.sessionState)?.correlationID
        #expect(started != nil && failed != nil && started != failed)
        #expect(failed == state)
    }
}
