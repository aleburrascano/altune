import AltuneShared
import AltuneStrings
import AltuneTelemetry
import Foundation

public enum AccountFormResult: Equatable, Sendable {
    case done
    case failed(message: String)
}

public enum SignUpFormResult: Equatable, Sendable {
    case signedIn
    case checkEmail
    case failed(message: String)
}

public enum PasswordFormResult: Equatable, Sendable {
    case updated
    case updatedOtherSessionsRemain
    case failed(message: String)
}

public struct OpenedLink: Sendable {
    public let intent: LinkIntent
    let opened: Journey<AuthLinkOpenedStart>
    let returned: Journey<OauthReturnedStart>?
    let parseMs: Int
}

public final class AccountFlows: Sendable {
    let service: AuthService
    private let links: LinkCompleter
    let telemetry: AccountTelemetry

    public init(service: AuthService) {
        self.service = service
        links = LinkCompleter(auth: service)
        telemetry = service.telemetry
    }

    public func openApp() -> Journey<AppOpenedStart> {
        telemetry.begin { ClientEvent.beginAppOpened(env: $0) }
    }

    public func resolveSession(_ opened: Journey<AppOpenedStart>) async -> SessionRead {
        let read = await service.currentSession()
        var signedIn = false
        if case .signedIn = read { signedIn = true }
        telemetry.record(ClientEvent.endSessionResolved(journey: opened, signedIn: signedIn))
        return read
    }

    public func signIn(
        _ draft: SignInDraft,
        journey started: Journey<SigninSubmittedStart>?
    ) async throws(AuthFailure) -> Session? {
        let journey = started ?? telemetry.begin { ClientEvent.beginSigninSubmitted(env: $0) }
        let validateStartedAt = telemetry.nowMs()
        guard let request = draft.request() else { return nil }
        let validateMs = telemetry.elapsedMs(since: validateStartedAt)
        do {
            let timed = try await service.signInTimed(request)
            telemetry.adoptOwner(timed.session.user.id)
            telemetry.record(
                ClientEvent.endSessionEstablished(
                    journey: journey, validateFormMs: validateMs, tokenRequestMs: timed.requestMs,
                    persistSessionMs: timed.persistMs))
            return timed.session
        } catch {
            if error != .cancelled {
                telemetry.failureShown(area: .signin, failure: error, message: error.userMessage)
            }
            throw error
        }
    }

    public func signUp(
        _ draft: SignUpDraft,
        journey started: Journey<SignupSubmittedStart>?
    ) async -> SignUpFormResult {
        let journey = started ?? telemetry.begin { ClientEvent.beginSignupSubmitted(env: $0) }
        let validateStartedAt = telemetry.nowMs()
        guard let request = draft.request() else {
            return .failed(message: invalidForm(area: .signup))
        }
        let validateMs = telemetry.elapsedMs(since: validateStartedAt)
        let mail = telemetry.begin { ClientEvent.beginMailRequestSent(env: $0) }
        let requestedAt = telemetry.nowMs()
        do {
            let outcome = try await service.signUp(request)
            let requestMs = telemetry.elapsedMs(since: requestedAt)
            telemetry.record(ClientEvent.endMailHandoffReported(journey: mail, accepted: true))
            return signedUpResult(
                outcome, journey: journey, validateMs: validateMs, requestMs: requestMs)
        } catch {
            telemetry.record(ClientEvent.endMailHandoffReported(journey: mail, accepted: false))
            let message = error.userMessage(for: .signUp)
            telemetry.failureShown(area: .signup, failure: error, message: message)
            return .failed(message: message)
        }
    }

    private func signedUpResult(
        _ outcome: SignUpOutcome,
        journey: Journey<SignupSubmittedStart>,
        validateMs: Int,
        requestMs: Int
    ) -> SignUpFormResult {
        let shown: SignUpFormResult
        switch outcome {
        case .signedIn:
            shown = .signedIn
        case .awaitingConfirmation:
            shown = .checkEmail
        case .alreadyRegistered:
            let message = AccountAction.signUp.failureMessage
            telemetry.failureShown(area: .signup, cause: .other, message: message)
            return .failed(message: message)
        }
        telemetry.record(
            ClientEvent.endSignupResult(
                journey: journey, validateFormMs: validateMs, signupRequestMs: requestMs))
        return shown
    }

    public func requestPasswordReset(
        _ draft: RecoveryDraft,
        journey started: Journey<RecoverSubmittedStart>?
    ) async -> AccountFormResult {
        let journey = started ?? telemetry.begin { ClientEvent.beginRecoverSubmitted(env: $0) }
        let validateStartedAt = telemetry.nowMs()
        guard let request = draft.request() else {
            return .failed(message: invalidForm(area: .recover))
        }
        let validateMs = telemetry.elapsedMs(since: validateStartedAt)
        let mail = telemetry.begin { ClientEvent.beginMailRequestSent(env: $0) }
        let requestedAt = telemetry.nowMs()
        do {
            try await service.requestPasswordReset(request)
            let requestMs = telemetry.elapsedMs(since: requestedAt)
            telemetry.record(ClientEvent.endMailHandoffReported(journey: mail, accepted: true))
            telemetry.record(
                ClientEvent.endCheckEmailNoticeShown(
                    journey: journey, validateFormMs: validateMs, recoverRequestMs: requestMs))
            return .done
        } catch {
            telemetry.record(ClientEvent.endMailHandoffReported(journey: mail, accepted: false))
            let message = error.userMessage(for: .recover)
            telemetry.failureShown(area: .recover, failure: error, message: message)
            return .failed(message: message)
        }
    }

    public func updatePassword(
        _ draft: NewPasswordDraft,
        journey started: Journey<PasswordSubmittedStart>?
    ) async -> PasswordFormResult {
        let journey = started ?? telemetry.begin { ClientEvent.beginPasswordSubmitted(env: $0) }
        let validateStartedAt = telemetry.nowMs()
        guard let request = draft.request() else {
            return .failed(message: invalidForm(area: .recover))
        }
        let validateMs = telemetry.elapsedMs(since: validateStartedAt)
        do {
            let timed = try await service.updatePasswordTimed(request)
            await adoptSessionOwner()
            telemetry.record(
                ClientEvent.endSessionEstablished(
                    journey: journey, validateFormMs: validateMs, updateRequestMs: timed.requestMs))
            return timed.outcome == .updated ? .updated : .updatedOtherSessionsRemain
        } catch {
            let message = error.userMessage(for: .updatePassword)
            telemetry.failureShown(area: .recover, failure: error, message: message)
            return .failed(message: message)
        }
    }

    public func signOut(journey: Journey<SignoutConfirmedStart>?) async throws(AuthFailure) {
        let confirmed = journey ?? telemetry.begin { ClientEvent.beginSignoutConfirmed(env: $0) }
        let finished = telemetry.sibling(of: confirmed) {
            ClientEvent.beginSignoutConfirmed(env: $0)
        }
        do {
            let telemetry = telemetry
            let timings = try await service.signOutTimed(beforeLocalEnd: {
                telemetry.record(ClientEvent.endSignoutFinished(journey: finished, signedOut: true))
                await telemetry.flushed()
            })
            telemetry.record(
                ClientEvent.endSignedOutScreenShown(
                    journey: confirmed, serverLogoutMs: timings.serverLogoutMs,
                    clearLocalDataMs: timings.clearLocalDataMs))
        } catch {
            telemetry.record(ClientEvent.endSignoutFinished(journey: finished, signedOut: false))
            throw error
        }
    }

    public func openLink(_ url: URL) -> OpenedLink? {
        let startedAt = telemetry.nowMs()
        guard let intent = service.linkHost.intent(of: url.absoluteString) else { return nil }
        let parseMs = telemetry.elapsedMs(since: startedAt)
        let opened = telemetry.begin { ClientEvent.beginAuthLinkOpened(env: $0) }
        var returned: Journey<OauthReturnedStart>?
        if case .code(let flow, _) = intent, flow == .oauth {
            returned = telemetry.begin { ClientEvent.beginOauthReturned(env: $0) }
        }
        return OpenedLink(intent: intent, opened: opened, returned: returned, parseMs: parseMs)
    }

    public func spend(_ link: OpenedLink) async -> LinkOutcome {
        let startedAt = telemetry.nowMs()
        let outcome = await links.complete(link.intent)
        let spendMs = telemetry.elapsedMs(since: startedAt)
        var signedInAfter = false
        if case .signedIn = await service.currentSession() { signedInAfter = true }
        let message = link.intent.failureMessage(for: outcome)
        if let message { reportLinkFailure(outcome, message: message) }
        telemetry.record(
            ClientEvent.endLinkOutcomeShown(
                journey: link.opened, outcome: outcome.eventOutcome, signedInAfter: signedInAfter,
                failureShown: message != nil, parseLinkMs: link.parseMs, verifyRequestMs: spendMs))
        if case .landed(.signedIn) = outcome, let returned = link.returned {
            await adoptSessionOwner()
            telemetry.record(
                ClientEvent.endSessionEstablished(
                    journey: returned, parseRedirectMs: link.parseMs,
                    codeExchangeRequestMs: spendMs))
        }
        return outcome
    }

    private func adoptSessionOwner() async {
        if case .signedIn(let session) = await service.currentSession() {
            telemetry.adoptOwner(session.user.id)
        }
    }

    private func reportLinkFailure(_ outcome: LinkOutcome, message: String) {
        let unreachable = outcome == .unreachable
        telemetry.failureShown(
            area: .link, cause: unreachable ? .network : .other,
            matches: unreachable == (message == Strings.Account.Link.Unreachable.failed))
    }

    private func invalidForm(area: EventFailureShownArea) -> String {
        let message = Strings.Account.Form.Invalid.failed
        telemetry.failureShown(area: area, cause: .other, message: message)
        return message
    }
}

extension LinkOutcome {
    fileprivate var eventOutcome: EventLinkOutcomeShownOutcome {
        switch self {
        case .landed(.signedIn): return .signedIn
        case .landed(.recovery): return .resetForm
        case .refused, .unreachable: return .failed
        }
    }
}
