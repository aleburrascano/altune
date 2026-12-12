import AltuneAuth
import AltuneAuthTesting
import AltuneStrings
import AltuneTelemetry
import Foundation
import Testing

private func link(_ text: String) throws -> URL {
    try #require(URL(string: text))
}

@Suite(.timeLimit(.minutes(1)))
struct LinkEventsTests {
    @Test("an email link that signs the person in reports its outcome on one id")
    func confirmLands() async throws {
        let rig = Rig()
        await rig.server.replyToVerify(with: .success(Fixtures.session()))
        let flows = rig.flows

        let opened = try #require(
            flows.openLink(link("altune://auth/confirm#token_hash=h1&type=signup")))
        let outcome = await flows.spend(opened)

        #expect(outcome == .landed(.signedIn))
        #expect(rig.events.types == [.authLinkOpened, .linkOutcomeShown])
        #expect(Set(rig.events.events.compactMap(\.correlationID)).count == 1)
        #expect(rig.events.payloadValue(.linkOutcomeShown, "outcome") == .string("signed_in"))
        #expect(rig.events.payloadValue(.linkOutcomeShown, "signed_in_after") == .bool(true))
        #expect(rig.events.payloadValue(.linkOutcomeShown, "failure_shown") == .bool(false))
        #expect(rig.events.payloadValue(.linkOutcomeShown, "parse_link_ms") != nil)
        #expect(rig.events.payloadValue(.linkOutcomeShown, "verify_request_ms") != nil)
    }

    @Test("a recovery link opens the reset form")
    func recoveryLands() async throws {
        let rig = Rig()
        await rig.server.replyToVerify(with: .success(Fixtures.session()))
        let flows = rig.flows

        let opened = try #require(
            flows.openLink(link("altune://auth/recovery#token_hash=h2&type=recovery")))
        _ = await flows.spend(opened)

        #expect(rig.events.payloadValue(.linkOutcomeShown, "outcome") == .string("reset_form"))
    }

    @Test("a link the server refuses shows a link failure worded as a refusal")
    func refused() async throws {
        let rig = Rig()
        await rig.server.replyToVerify(with: .failure(Fixtures.refused(403)))
        let flows = rig.flows

        let opened = try #require(
            flows.openLink(link("altune://auth/confirm#token_hash=h3&type=signup")))
        let outcome = await flows.spend(opened)

        #expect(outcome == .refused)
        #expect(rig.events.payloadValue(.failureShown, "area") == .string("link"))
        #expect(rig.events.payloadValue(.failureShown, "cause") == .string("other"))
        #expect(rig.events.payloadValue(.failureShown, "reason_matches_cause") == .bool(true))
        #expect(rig.events.payloadValue(.linkOutcomeShown, "outcome") == .string("failed"))
        #expect(rig.events.payloadValue(.linkOutcomeShown, "failure_shown") == .bool(true))
        #expect(rig.events.payloadValue(.linkOutcomeShown, "signed_in_after") == .bool(false))
    }

    @Test("a link that could not be reached is a network failure worded as one")
    func unreachable() async throws {
        let rig = Rig()
        await rig.server.replyToVerify(with: .failure(.unreachable(message: "offline")))
        let flows = rig.flows

        let opened = try #require(
            flows.openLink(link("altune://auth/confirm#token_hash=h4&type=signup")))
        _ = await flows.spend(opened)

        #expect(rig.events.payloadValue(.failureShown, "cause") == .string("network"))
        #expect(rig.events.payloadValue(.failureShown, "reason_matches_cause") == .bool(true))
    }

    @Test("a link that is refused for someone already signed in is recorded as signed in after")
    func refusedWhileSignedIn() async throws {
        let rig = Rig(stored: Fixtures.session())
        let flows = rig.flows

        let opened = try #require(
            flows.openLink(link("altune://auth/confirm#token_hash=h5&type=signup")))
        _ = await flows.spend(opened)

        #expect(rig.events.payloadValue(.linkOutcomeShown, "signed_in_after") == .bool(true))
        #expect(rig.events.payloadValue(.linkOutcomeShown, "failure_shown") == .bool(true))
    }

    @Test("an address that is not an auth link sends nothing")
    func notALink() throws {
        let rig = Rig()

        #expect(rig.flows.openLink(try link("https://example.test/elsewhere")) == nil)
        #expect(rig.events.events.isEmpty)
    }
}

@Suite(.timeLimit(.minutes(1)))
struct GoogleEventsTests {
    private func run(
        _ rig: Rig,
        area: EventFailureShownArea = .signin,
        authenticate: @MainActor (URL) async throws -> URL?
    ) async -> AccountFormResult {
        let journey = rig.events.begin({ ClientEvent.beginOauthStarted(env: $0) }, clock: rig.clock)
        return await rig.flows.continueWithGoogle(
            journey: journey, area: area, authenticate: authenticate)
    }

    @Test("a Google sign-in that lands ends signed in and establishes the session")
    func lands() async throws {
        let rig = Rig()
        await rig.server.replyToExchange(with: .success(Fixtures.session()))

        let result = await run(rig) { _ in try link("altune://auth/callback?code=c1") }

        #expect(result == .done)
        #expect(
            rig.events.types == [
                .oauthStarted, .authLinkOpened, .oauthReturned, .linkOutcomeShown,
                .sessionEstablished, .oauthFinished,
            ])
        #expect(rig.events.payloadValue(.oauthFinished, "signed_in") == .bool(true))
        #expect(rig.events.payloadValue(.oauthFinished, "cancelled") == .bool(false))
        #expect(rig.events.payloadValue(.sessionEstablished, "parse_redirect_ms") != nil)
        #expect(rig.events.payloadValue(.sessionEstablished, "code_exchange_request_ms") != nil)
    }

    @Test("leaving the browser is a cancel, not a failure")
    func cancelled() async {
        let rig = Rig()

        let result = await run(rig) { _ in nil }

        #expect(result == .done)
        #expect(rig.events.types == [.oauthStarted, .oauthFinished])
        #expect(rig.events.payloadValue(.oauthFinished, "cancelled") == .bool(true))
        #expect(rig.events.payloadValue(.oauthFinished, "signed_in") == .bool(false))
    }

    @Test("a browser that cannot open is a failure with its own cause")
    func browserUnavailable() async {
        let rig = Rig()

        let result = await run(rig, area: .signup) { _ in throw AuthFailure.cancelled }

        #expect(result == .failed(message: Strings.Account.Oauth.failed))
        #expect(
            rig.events.payloadValue(.oauthFinished, "failure_cause")
                == .string("browser_unavailable"))
        #expect(rig.events.payloadValue(.failureShown, "area") == .string("signup"))
    }

    @Test("a return that is not an auth link is a lost redirect")
    func redirectLost() async {
        let rig = Rig()

        _ = await run(rig) { _ in try link("https://example.test/other") }

        #expect(
            rig.events.payloadValue(.oauthFinished, "failure_cause") == .string("redirect_lost"))
    }

    @Test("a code the server refuses ends with code_refused and a link failure")
    func codeRefused() async {
        let rig = Rig()
        await rig.server.replyToExchange(with: .failure(Fixtures.refused(400)))

        let result = await run(rig) { _ in try link("altune://auth/callback?code=c2") }

        guard case .failed = result else {
            Issue.record("expected a failure, got \(result)")
            return
        }
        #expect(rig.events.payloadValue(.oauthFinished, "failure_cause") == .string("code_refused"))
        #expect(rig.events.payloadValue(.failureShown, "area") == .string("link"))
        #expect(rig.events.events(.sessionEstablished).isEmpty)
    }

    @Test("a sign-up screen starts its own Google journey when the action sent none")
    func ownJourney() async {
        let rig = Rig()

        _ = await rig.flows.continueWithGoogle(journey: nil, area: .signup) { _ in nil }

        #expect(rig.events.types == [.oauthStarted, .oauthFinished])
    }
}
