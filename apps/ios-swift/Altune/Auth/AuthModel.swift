import AltuneAuth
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
    var draft = SignInDraft()

    private let service: AuthService

    init(service: AuthService) {
        self.service = service
    }

    func start() async {
        let events = await service.events()
        await restore()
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
            phase = .signedOut
        case .unavailable(let failure):
            phase = .unavailable(message: failure.userMessage)
        }
    }

    private func apply(_ event: AuthEvent) {
        switch event {
        case .signedIn(let session), .tokenRefreshed(let session):
            phase = .signedIn(session.user)
        case .signedOut:
            phase = .signedOut
        }
    }
}
