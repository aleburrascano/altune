import AltuneShared
import Observation

@MainActor
@Observable
package final class DownloadsStore {
    private(set) var state = DownloadsState.empty

    @ObservationIgnored private(set) var tracks = LifecycleState.empty
    @ObservationIgnored private var isCutOff = false
    @ObservationIgnored private var isPart = false
    @ObservationIgnored private let timers: any Timers
    @ObservationIgnored private var life: Lifetime<TrackID>

    init(timers: any Timers) {
        self.timers = timers
        life = Lifetime(timers: timers)
    }

    @discardableResult
    package func send(_ event: LifecycleEvent) -> Bool {
        guard let step = Lifecycle.next(tracks, event) else { return false }
        for command in step.commands { run(command) }
        tracks = step.state
        show()
        return true
    }

    package func setCutOff(_ isCutOff: Bool) {
        self.isCutOff = isCutOff
        show()
    }

    package func setPart(_ isPart: Bool) {
        self.isPart = isPart
        show()
    }

    private func show() {
        let shown = DownloadsState(items: tracks.shown, isCutOff: isCutOff, isPart: isPart)
        if shown != state { state = shown }
    }

    private func run(_ command: TimerCommand) {
        switch command {
        case .stop(let trackID):
            life.stop(trackID)
        case .stopAll:
            life.end()
            life = Lifetime(timers: timers)
        case .start(let trackID, let milliseconds):
            life.after(trackID, milliseconds: milliseconds) { [weak self] in
                self?.send(.timeUp(trackID))
            }
        }
    }
}
