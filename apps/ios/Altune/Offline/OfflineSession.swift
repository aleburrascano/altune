import AltuneOffline

struct SavedCheck {
    let verification: SavedVerification
    let indexLoadMs: Int?
}

@MainActor
final class OfflineSession {
    private let service: OfflineService
    private var previous: Task<Void, Never>?
    private var reported = false

    var onChecked: (@MainActor (SavedCheck) -> Void)?

    init(service: OfflineService) {
        self.service = service
    }

    func phaseChanged(to phase: AuthModel.Phase) {
        switch phase {
        case .signedIn(let user):
            run { [weak self] service in
                await service.signIn(userID: user.id)
                self?.reportChecked()
            }
        case .signedOut:
            run { _ = await $0.signOut() }
        case .restoring, .unavailable:
            break
        }
    }

    func sceneBecameActive() {
        service.reconcile()
    }

    func audioReplaced(trackID: String) {
        service.repinIfPinned(trackID)
    }

    func untilSettled() async {
        await previous?.value
    }

    private func reportChecked() {
        guard !reported, let verification = service.verification else { return }
        reported = true
        onChecked?(SavedCheck(verification: verification, indexLoadMs: service.indexLoadMs))
    }

    private func run(_ step: @escaping @MainActor (OfflineService) async -> Void) {
        let before = previous
        previous = Task { [service] in
            await before?.value
            await step(service)
        }
    }
}
