import AltuneAuth
import AltuneShared
import AltuneStrings
import AltuneTelemetry
import Foundation
import Observation

@MainActor
@Observable
final class AuthModel {
    enum Phase: Equatable {
        case restoring
        case signedOut
        case signedIn(AuthUser)
        case unavailable(message: String)
    }

    enum Submission: Equatable {
        case idle
        case submitting
        case failed(message: String)
    }

    private(set) var phase = Phase.restoring
    private(set) var submission = Submission.idle
    private(set) var signOutMessage: String?
    private(set) var recoveryPending = false {
        didSet {
            guard recoveryPending != oldValue else { return }
            recoveryWindow = recoveryPending ? RecoveryWindow(openedAt: clock.now()) : nil
        }
    }
    private(set) var recoveryWindow: RecoveryWindow?
    private(set) var linkFailure: String?
    private(set) var passwordNotice: String?
    var draft = SignInDraft()
    @ObservationIgnored private(set) var openedForQueue: Journey<AppOpenedStart>?
    @ObservationIgnored private(set) var openedForSaved: Journey<AppOpenedStart>?

    private let service: AuthService
    private let flows: AccountFlows
    private let authenticator: any WebAuthenticator
    let clock: any WallClock

    init(
        service: AuthService,
        authenticator: any WebAuthenticator = SystemWebAuthenticator(),
        clock: any WallClock = SystemWallClock()
    ) {
        self.clock = clock
        self.service = service
        self.flows = AccountFlows(service: service)
        self.authenticator = authenticator
    }

    func start(opening launchLink: URL? = nil) async {
        let opened = flows.openApp()
        openedForQueue = opened.fork()
        openedForSaved = opened.fork()
        let events = await service.events()
        await restore(resolving: opened)
        if let launchLink { await handle(url: launchLink) }
        for await event in events {
            apply(event)
        }
    }

    func restore(resolving opened: Journey<AppOpenedStart>? = nil) async {
        guard let opened else {
            apply(await service.currentSession())
            return
        }
        apply(await flows.resolveSession(opened))
    }

    func retryRestore() async {
        phase = .restoring
        await restore()
    }

    func signIn(journey: Journey<SigninSubmittedStart>? = nil) async {
        guard submission != .submitting, draft.canSubmit else { return }
        submission = .submitting
        do {
            guard let session = try await flows.signIn(draft, journey: journey) else {
                submission = .idle
                return
            }
            draft.password = ""
            submission = .idle
            phase = .signedIn(session.user)
        } catch .cancelled {
            submission = .idle
        } catch {
            submission = .failed(message: error.userMessage)
        }
    }

    func signOut(journey: Journey<SignoutConfirmedStart>? = nil) async {
        signOutMessage = nil
        do {
            try await flows.signOut(journey: journey)
            phase = .signedOut
        } catch {
            signOutMessage = Strings.Account.SignOut.Reason.failed(reason: error.userMessage)
        }
    }

    private func apply(_ read: SessionRead) {
        switch read {
        case .signedIn(let session):
            phase = .signedIn(session.user)
        case .signedOut:
            endSession()
        case .unavailable(let failure):
            phase = .unavailable(message: failure.userMessage)
        }
    }

    private func apply(_ event: AuthEvent) {
        switch event {
        case .signedIn(let session), .tokenRefreshed(let session):
            phase = .signedIn(session.user)
        case .signedOut:
            endSession()
        }
    }

    fileprivate func endSession() {
        recoveryPending = false
        phase = .signedOut
    }
}

typealias FormResult = AccountFormResult
typealias SignUpResult = SignUpFormResult

extension AuthModel {
    func dismissLinkFailure() {
        linkFailure = nil
    }

    func dismissPasswordNotice() {
        passwordNotice = nil
    }

    func handle(url: URL) async {
        guard let (intent, outcome) = await complete(url: url) else { return }
        linkFailure = intent.failureMessage(for: outcome)
    }

    func signUp(
        _ draft: SignUpDraft,
        journey: Journey<SignupSubmittedStart>? = nil
    ) async -> SignUpResult {
        await flows.signUp(draft, journey: journey)
    }

    func requestPasswordReset(
        _ draft: RecoveryDraft,
        journey: Journey<RecoverSubmittedStart>? = nil
    ) async -> FormResult {
        await flows.requestPasswordReset(draft, journey: journey)
    }

    func updatePassword(
        _ draft: NewPasswordDraft,
        journey: Journey<PasswordSubmittedStart>? = nil
    ) async -> FormResult {
        switch await flows.updatePassword(draft, journey: journey) {
        case .updated:
            recoveryPending = false
            return .done
        case .updatedOtherSessionsRemain:
            passwordNotice = Self.othersRemainNotice
            recoveryPending = false
            return .done
        case .failed(let message):
            return .failed(message: message)
        }
    }

    func continueWithGoogle(
        journey: Journey<OauthStartedStart>? = nil,
        area: EventFailureShownArea = .signin
    ) async -> FormResult {
        let authenticator = authenticator
        return await flows.continueWithGoogle(journey: journey, area: area) { address in
            try await authenticator.authenticate(
                url: address, callbackScheme: AppConfig.authLinkScheme)
        }
    }

    private static let othersRemainNotice = Strings.Account.NewPassword.OthersRemain.status

    private func complete(url: URL) async -> (LinkIntent, LinkOutcome)? {
        guard let link = flows.openLink(url) else { return nil }
        let intent = link.intent
        let before = recoveryPending
        if intent.opensRecovery { recoveryPending = true }
        let outcome = await flows.spend(link)
        if intent.opensRecovery, outcome != .landed(.recovery) { recoveryPending = before }
        return (intent, outcome)
    }
}

extension LinkIntent {
    fileprivate var opensRecovery: Bool {
        switch self {
        case .code(let flow, _): return flow == .recovery
        case .hash(let type, _): return type == .recovery
        case .invalid, .refused: return false
        }
    }
}
