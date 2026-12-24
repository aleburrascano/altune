@MainActor
final class Retries {
    private let parts: SessionParts
    private let onStarted: @MainActor (TrackID) -> Void
    private var latest: [TrackID: Task<RetryOutcome, Never>] = [:]

    init(_ parts: SessionParts, onStarted: @escaping @MainActor (TrackID) -> Void) {
        self.parts = parts
        self.onStarted = onStarted
    }

    func retry(_ trackID: TrackID) async -> RetryOutcome {
        let isNew = parts.store.send(.retry(trackID, .sent))
        if !isNew, let running = latest[trackID] { return await running.value }
        let sent = Task { [acquisition = parts.acquisition] in
            await acquisition.retry(trackID: trackID)
        }
        latest[trackID] = sent
        let outcome = await sent.value
        guard !parts.life.isOver else { return outcome }
        if latest[trackID] == sent {
            latest[trackID] = nil
            show(outcome, for: trackID)
        }
        if outcome.changesLibrary { parts.refresh.ask() }
        return outcome
    }

    private func show(_ outcome: RetryOutcome, for trackID: TrackID) {
        switch outcome {
        case .started:
            parts.store.send(.retry(trackID, .accepted))
            onStarted(trackID)
        case .refused(let refusal):
            parts.store.send(.retry(trackID, .refused(refusal)))
        }
    }
}
