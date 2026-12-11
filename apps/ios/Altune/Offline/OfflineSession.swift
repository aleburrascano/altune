import AltuneOffline

@MainActor
final class OfflineSession {
    private let service: OfflineService
    private var previous: Task<Void, Never>?

    init(service: OfflineService) {
        self.service = service
    }

    func phaseChanged(to phase: AuthModel.Phase) {
        switch phase {
        case .signedIn(let user):
            run { await $0.signIn(userID: user.id) }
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

    private func run(_ step: @escaping @MainActor (OfflineService) async -> Void) {
        let before = previous
        previous = Task { [service] in
            await before?.value
            await step(service)
        }
    }
}
