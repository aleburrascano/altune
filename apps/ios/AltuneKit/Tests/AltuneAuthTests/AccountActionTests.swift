import AltuneAuth
import AltuneAuthTesting
import AltuneShared
import AltuneTelemetry
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct AccountActionTests {
    private let clock = ManualWallClock(start: Fixtures.start)

    private var env: JourneyEnv {
        JourneyEnv(clock: clock, newCorrelationID: { "journey-1" })
    }

    private func performed(_ action: ActionName) -> JSONValue? {
        ClientEvent.buildActionPerformed(action: action).payload?["action"]
    }

    @Test("[sign-in.form.submit] the tap begins the signin_submitted journey")
    func signInSubmit() {
        let started = ClientEvent.beginSigninSubmitted(env: env)
        #expect(started.event.type == .signinSubmitted)
        #expect(started.event.correlationID == "journey-1")
        #expect(ActionName.signInFormSubmit.rawValue == "sign-in.form.submit")
    }

    @Test("[sign-in.google.start] the tap begins the oauth_started journey")
    func signInGoogle() {
        let started = ClientEvent.beginOauthStarted(env: env)
        #expect(started.event.type == .oauthStarted)
        #expect(started.event.correlationID == "journey-1")
        #expect(ActionName.signInGoogleStart.rawValue == "sign-in.google.start")
    }

    @Test("[sign-in.forgot-password.open] is recorded as an action by its catalog name")
    func signInForgotPassword() {
        #expect(performed(.signInForgotPasswordOpen) == .string("sign-in.forgot-password.open"))
    }

    @Test("[sign-in.sign-up.open] is recorded as an action by its catalog name")
    func signInSignUp() {
        #expect(performed(.signInSignUpOpen) == .string("sign-in.sign-up.open"))
    }

    @Test("[sign-up.form.submit] the tap begins the signup_submitted journey")
    func signUpSubmit() {
        let started = ClientEvent.beginSignupSubmitted(env: env)
        #expect(started.event.type == .signupSubmitted)
        #expect(started.event.correlationID == "journey-1")
        #expect(ActionName.signUpFormSubmit.rawValue == "sign-up.form.submit")
    }

    @Test("[sign-up.google.start] is an action and the model begins the Google journey itself")
    func signUpGoogle() async {
        let rig = Rig()
        _ = await rig.flows.continueWithGoogle(journey: nil, area: .signup) { _ in nil }
        #expect(rig.events.types.first == .oauthStarted)
        #expect(performed(.signUpGoogleStart) == .string("sign-up.google.start"))
    }

    @Test("[sign-up.sign-in.open] is recorded as an action by its catalog name")
    func signUpSignIn() {
        #expect(performed(.signUpSignInOpen) == .string("sign-up.sign-in.open"))
    }

    @Test("[sign-up.notice.leave] is recorded as an action by its catalog name")
    func signUpNotice() {
        #expect(performed(.signUpNoticeLeave) == .string("sign-up.notice.leave"))
    }

    @Test("[password-recovery.request.submit] the tap begins the recover_submitted journey")
    func recoverSubmit() {
        let started = ClientEvent.beginRecoverSubmitted(env: env)
        #expect(started.event.type == .recoverSubmitted)
        #expect(started.event.correlationID == "journey-1")
        #expect(
            ActionName.passwordRecoveryRequestSubmit.rawValue == "password-recovery.request.submit")
    }

    @Test("[password-recovery.sign-in.open] is recorded as an action by its catalog name")
    func recoverSignIn() {
        #expect(performed(.passwordRecoverySignInOpen) == .string("password-recovery.sign-in.open"))
    }

    @Test("[password-recovery.password.submit] the tap begins the password_submitted journey")
    func passwordSubmit() {
        let started = ClientEvent.beginPasswordSubmitted(env: env)
        #expect(started.event.type == .passwordSubmitted)
        #expect(started.event.correlationID == "journey-1")
        #expect(
            ActionName.passwordRecoveryPasswordSubmit.rawValue
                == "password-recovery.password.submit")
    }

    @Test("[password-recovery.expired-link.leave] is recorded as an action by its catalog name")
    func expiredLinkLeave() {
        #expect(
            performed(.passwordRecoveryExpiredLinkLeave)
                == .string("password-recovery.expired-link.leave"))
    }

    @Test("[auth-links.failure.leave] is recorded as an action by its catalog name")
    func linkFailureLeave() {
        #expect(performed(.authLinksFailureLeave) == .string("auth-links.failure.leave"))
    }
}

@Suite(.timeLimit(.minutes(1)))
struct AccountRelayTests {
    @Test("events sent before the telemetry exists are held and delivered when it is bound")
    func heldUntilBound() async {
        let relay = AccountEventRelay()
        let seen = EventRecorder()
        let clock = ManualWallClock(start: Fixtures.start)
        let telemetry = AccountTelemetry(relay: relay, clock: clock)
        let service = AuthService(
            server: FakeAuthServer(), store: InMemorySessionStore(holding: nil), clock: clock,
            verifiers: InMemoryVerifierStore(holding: nil), linkHost: .altune,
            digest: Fixtures.sha256, telemetry: telemetry)

        let flows = AccountFlows(service: service)
        let opened = flows.openApp()
        #expect(seen.events.isEmpty)

        relay.bind { seen.append($0) }
        #expect(seen.types == [.appOpened])

        _ = await flows.resolveSession(opened)
        #expect(seen.types == [.appOpened, .sessionResolved])
    }

    @Test("a silent telemetry lets an account call finish with nothing sent")
    func silent() async throws {
        let clock = ManualWallClock(start: Fixtures.start)
        let server = FakeAuthServer()
        await server.replyToSignIn(with: .success(Fixtures.session()))
        let service = AuthService(
            server: server, store: InMemorySessionStore(holding: nil), clock: clock,
            verifiers: InMemoryVerifierStore(holding: nil), linkHost: .altune,
            digest: Fixtures.sha256)

        let session = try await service.signIn(
            #require(SignInDraft(email: "u1@altune.test", password: "pw").request()))

        #expect(session == Fixtures.session())
    }
}
