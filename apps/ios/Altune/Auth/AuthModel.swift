import AltuneAuth
import AltuneShared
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
    /// The five minutes a reset link stays usable after it opened (`RecoveryWindow`).
    private(set) var recoveryWindow: RecoveryWindow?
    private(set) var linkFailure: String?
    private(set) var passwordNotice: String?
    var draft = SignInDraft()

    private let service: AuthService
    private let links: LinkCompleter
    private let linkHost: AuthLinkHost
    private let authenticator: any WebAuthenticator
    let clock: any WallClock

    init(
        service: AuthService,
        linkHost: AuthLinkHost = AppConfig.authLinkHost,
        authenticator: any WebAuthenticator = SystemWebAuthenticator(),
        clock: any WallClock = SystemWallClock()
    ) {
        self.clock = clock
        self.service = service
        self.links = LinkCompleter(auth: service)
        self.linkHost = linkHost
        self.authenticator = authenticator
    }

    func start(opening launchLink: URL? = nil) async {
        let events = await service.events()
        await restore()
        if let launchLink { await handle(url: launchLink) }
        for await event in events {
            apply(event)
        }
    }

    func restore() async {
        apply(await service.currentSession())
    }

    func retryRestore() async {
        phase = .restoring
        await restore()
    }

    func signIn() async {
        guard submission != .submitting, let request = draft.request() else { return }
        submission = .submitting
        do {
            let session = try await service.signIn(request)
            draft.password = ""
            submission = .idle
            phase = .signedIn(session.user)
        } catch .cancelled {
            submission = .idle
        } catch {
            submission = .failed(message: error.userMessage)
        }
    }

    func signOut() async {
        signOutMessage = nil
        do {
            try await service.signOut()
            phase = .signedOut
        } catch {
            signOutMessage = "Couldn't sign out. \(error.userMessage)"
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

enum FormResult: Equatable {
    case done
    case failed(message: String)
}

enum SignUpResult: Equatable {
    case signedIn
    case checkEmail
    case failed(message: String)
}

extension AuthModel {
    private static let providerFailure = "Couldn't sign in with that provider. Please try again."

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

    func signUp(_ draft: SignUpDraft) async -> SignUpResult {
        guard let request = draft.request() else { return .failed(message: Self.invalidForm) }
        do {
            switch try await service.signUp(request) {
            case .signedIn: return .signedIn
            case .awaitingConfirmation: return .checkEmail
            case .alreadyRegistered: return .failed(message: AccountAction.signUp.failureMessage)
            }
        } catch {
            return .failed(message: error.userMessage(for: .signUp))
        }
    }

    func requestPasswordReset(_ draft: RecoveryDraft) async -> FormResult {
        guard let request = draft.request() else { return .failed(message: Self.invalidForm) }
        do {
            try await service.requestPasswordReset(request)
            return .done
        } catch {
            return .failed(message: error.userMessage(for: .recover))
        }
    }

    func updatePassword(_ draft: NewPasswordDraft) async -> FormResult {
        guard let request = draft.request() else { return .failed(message: Self.invalidForm) }
        do {
            let outcome = try await service.updatePassword(request)
            if outcome == .updatedOtherSessionsRemain {
                passwordNotice = Self.othersRemainNotice
            }
            recoveryPending = false
            return .done
        } catch {
            return .failed(message: error.userMessage(for: .updatePassword))
        }
    }

    func continueWithGoogle() async -> FormResult {
        let address: URL
        do {
            address = try await service.googleSignInURL()
        } catch {
            return .failed(message: error.userMessage)
        }
        let callback: URL?
        do {
            callback = try await authenticator.authenticate(
                url: address, callbackScheme: AppConfig.authLinkScheme)
        } catch {
            return .failed(message: Self.providerFailure)
        }
        guard let callback else { return .done }
        guard let (intent, outcome) = await complete(url: callback) else {
            return .failed(message: Self.providerFailure)
        }
        guard let message = intent.failureMessage(for: outcome) else { return .done }
        return .failed(message: message)
    }

    private static let othersRemainNotice =
        "Password updated. We couldn't sign out your other devices. They may still be signed in."
    private static let invalidForm = "Check the highlighted fields and try again."

    private func complete(url: URL) async -> (LinkIntent, LinkOutcome)? {
        guard let intent = linkHost.intent(of: url.absoluteString) else { return nil }
        let before = recoveryPending
        if intent.opensRecovery { recoveryPending = true }
        let outcome = await links.complete(intent)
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
