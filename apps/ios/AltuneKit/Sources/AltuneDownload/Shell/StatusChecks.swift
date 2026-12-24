@MainActor
final class StatusChecks {
    private static let mostOpen = 6
    private static let mostEndedWaiting = 256
    private static let roundMilliseconds = 10_000

    private struct EndedTrack {
        let trackID: TrackID
        let onReport: @MainActor (StatusReport) -> Void
    }

    private enum Question {
        case ended(EndedTrack)
        case owed(TrackID)

        var trackID: TrackID {
            switch self {
            case .ended(let track): track.trackID
            case .owed(let trackID): trackID
            }
        }
    }

    private let parts: SessionParts
    private let onAnswer: @MainActor (StatusReport, TrackID) -> Void
    private var owed = OwedAnswers()
    private var ended: [EndedTrack] = []
    private var open = 0
    private var isPaused = false

    init(_ parts: SessionParts, onAnswer: @escaping @MainActor (StatusReport, TrackID) -> Void) {
        self.parts = parts
        self.onAnswer = onAnswer
    }

    func askAboutEnd(
        of trackID: TrackID, _ onReport: @escaping @MainActor (StatusReport) -> Void
    ) {
        ended.append(EndedTrack(trackID: trackID, onReport: onReport))
        goOn()
        if ended.count > Self.mostEndedWaiting { ended.removeFirst().onReport(.unknown) }
    }

    func pause() {
        isPaused = true
        owed.forgetLoss()
        planRound()
    }

    func resume() {
        isPaused = false
        eventsLost()
    }

    func eventsLost() {
        if owed.eventsLost(in: parts.store.tracks) { parts.refresh.ask() }
        goOn()
    }

    func trackChanged(_ trackID: TrackID) {
        owed.trackChanged(trackID)
        goOn()
    }

    private func goOn() {
        while open < Self.mostOpen, let question = nextQuestion() { ask(question) }
        planRound()
    }

    private func nextQuestion() -> Question? {
        if !ended.isEmpty { return .ended(ended.removeFirst()) }
        guard !isPaused else { return nil }
        return owed.next(in: parts.store.tracks).map(Question.owed)
    }

    private func ask(_ question: Question) {
        open += 1
        Task { [acquisition = parts.acquisition] in
            take(await acquisition.status(trackID: question.trackID), for: question)
        }
    }

    private func take(_ report: StatusReport, for question: Question) {
        guard !parts.life.isOver else { return }
        open -= 1
        switch (question, report) {
        case (.ended(let track), _): track.onReport(report)
        case (.owed(let trackID), .unknown), (.owed(let trackID), .replacing):
            owed.unsettled(trackID)
        case (.owed(let trackID), .ended), (.owed(let trackID), .pending),
            (.owed(let trackID), .missing):
            if owed.answered(trackID) { onAnswer(report, trackID) }
        }
        goOn()
    }

    private func planRound() {
        guard !isPaused, owed.needsRound else { return parts.life.stop(.statusRound) }
        guard !parts.life.has(.statusRound) else { return }
        parts.life.after(.statusRound, milliseconds: Self.roundMilliseconds) { [weak self] in
            self?.roundCame()
        }
    }

    private func roundCame() {
        if owed.roundCame(in: parts.store.tracks) { parts.refresh.ask() }
        goOn()
    }
}
