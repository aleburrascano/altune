@MainActor
final class RunningList {
    private struct Question {
        let number: Int
        var failed: Set<TrackID>
        var deleted: Set<TrackID> = []
        var hasMissedAnEnd = false
    }

    private let parts: SessionParts
    private let onRowChanged: @MainActor (TrackID) -> Void
    private var question: Question?
    private var questionsAsked = 0
    private var isLastListPart = false

    init(_ parts: SessionParts, onRowChanged: @escaping @MainActor (TrackID) -> Void) {
        self.parts = parts
        self.onRowChanged = onRowChanged
    }

    func ask() {
        ask(failed: Set(parts.store.tracks.failedIDs))
    }

    func trackEnding() {
        if question != nil {
            question?.hasMissedAnEnd = true
        } else if isLastListPart {
            ask()
        }
    }

    func heard(_ news: TrackNews, about trackID: TrackID) {
        question?.failed.remove(trackID)
        if news == .deleted { question?.deleted.insert(trackID) }
    }

    func retried(_ trackID: TrackID) {
        question?.failed.remove(trackID)
    }

    private func ask(failed: Set<TrackID>) {
        questionsAsked += 1
        let number = questionsAsked
        question = Question(number: number, failed: failed)
        Task { [acquisition = parts.acquisition] in
            take(await acquisition.running(), for: number)
        }
    }

    private func take(_ list: RunningTracks?, for number: Int) {
        guard !parts.life.isOver, let question, question.number == number else { return }
        self.question = nil
        if let list { show(list, for: question) }
        if question.hasMissedAnEnd && isLastListPart { ask(failed: question.failed) }
    }

    private func show(_ list: RunningTracks, for question: Question) {
        let kept = list.tracks.filter { !question.deleted.contains($0.id) }
        let before = parts.store.tracks
        parts.store.send(.listed(kept, failedWhenAsked: question.failed))
        let after = parts.store.tracks
        for track in kept where after.row(track.id) != before.row(track.id) {
            onRowChanged(track.id)
        }
        isLastListPart = list.partOf != nil
        parts.store.setPart(list.partOf.map { after.runningCount < $0 } ?? false)
    }
}
