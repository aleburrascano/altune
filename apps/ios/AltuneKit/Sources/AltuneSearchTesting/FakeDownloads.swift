import AltuneSearch
import AltuneTestSupport

package actor FakeDownloads: DownloadsPort {
    package let log = CallLog<TrackID>()

    private var answer = RetryAnswer.started

    package init() {}

    package func answerRetries(with answer: RetryAnswer) { self.answer = answer }

    package func retry(_ trackID: TrackID, _ writing: Writing) async -> RetryAnswer {
        await log.record(trackID)
        return answer
    }
}
