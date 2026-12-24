@MainActor
final class RunningList {
    private struct Question {
        let number: Int
        var failed: Set<TrackID>
        var deleted: Set<TrackID> = []
    }

    private let parts: SessionParts
    private let onRowChanged: @MainActor (TrackID) -> Void
    private var question: Question?
    private var questionsAsked = 0

    init(_ parts: SessionParts, onRowChanged: @escaping @MainActor (TrackID) -> Void) {
        self.parts = parts
        self.onRowChanged = onRowChanged
    }

    func ask() {
        questionsAsked += 1
        let number = questionsAsked
        question = Question(number: number, failed: Set(parts.store.tracks.failedIDs))
        Task { [acquisition = parts.acquisition] in
            take(await acquisition.running(), for: number)
        }
    }

    func heard(_ news: TrackNews, about trackID: TrackID) {
        question?.failed.remove(trackID)
        if news == .deleted { question?.deleted.insert(trackID) }
    }

    func retried(_ trackID: TrackID) {
        question?.failed.remove(trackID)
    }

    private func take(_ list: RunningTracks?, for number: Int) {
        guard !parts.life.isOver, let question, question.number == number else { return }
        self.question = nil
        guard let list else { return }
        let kept = list.tracks.filter { !question.deleted.contains($0.id) }
        let before = parts.store.tracks
        parts.store.send(.listed(kept, failedWhenAsked: question.failed))
        for track in kept where parts.store.tracks.row(track.id) != before.row(track.id) {
            onRowChanged(track.id)
        }
    }
}
