import AltuneDownload

@MainActor
final class FakeAcquisition: AcquisitionPort {
    private struct Question {
        let trackID: TrackID
        let reply: CheckedContinuation<StatusReport, Never>
    }

    private(set) var retried: [TrackID] = []
    private(set) var asked: [TrackID] = []
    private var retries: [CheckedContinuation<RetryOutcome, Never>] = []
    private var questions: [Question] = []

    func retry(trackID: TrackID) async -> RetryOutcome {
        retried.append(trackID)
        return await withCheckedContinuation { retries.append($0) }
    }

    func status(trackID: TrackID) async -> StatusReport {
        asked.append(trackID)
        return await withCheckedContinuation {
            questions.append(Question(trackID: trackID, reply: $0))
        }
    }

    func answerOldestRetry(_ outcome: RetryOutcome) {
        retries.removeFirst().resume(returning: outcome)
    }

    func answer(_ trackID: TrackID, _ report: StatusReport) {
        guard let index = questions.firstIndex(where: { $0.trackID == trackID }) else { return }
        questions.remove(at: index).reply.resume(returning: report)
    }
}
