import AltuneSearch
import Foundation

package final class RecordingPlayback: PlaybackPort, @unchecked Sendable {
    private let lock = NSLock()
    private var played: [PlayRequest] = []
    private let outcome: PlayOutcome

    package init(outcome: PlayOutcome = PlayOutcome(started: false, notice: "player coming")) {
        self.outcome = outcome
    }

    package var requests: [PlayRequest] {
        lock.withLock { played }
    }

    package func play(_ request: PlayRequest) -> PlayOutcome {
        lock.withLock { played.append(request) }
        return outcome
    }
}
