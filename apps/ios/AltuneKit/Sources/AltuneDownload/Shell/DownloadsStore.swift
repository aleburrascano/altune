import AltuneShared
import Observation

@MainActor
@Observable
public final class DownloadsStore {
    public private(set) var state = DownloadsState.empty

    @ObservationIgnored private var lifecycle = LifecycleState.empty
    @ObservationIgnored private var stream = StreamState.connecting
    @ObservationIgnored private let scheduler: any Timers
    @ObservationIgnored private var timers: [TrackID: @MainActor () -> Void] = [:]

    package init(scheduler: any Timers) {
        self.scheduler = scheduler
    }

    package func row(_ trackID: TrackID) -> Row? {
        lifecycle.row(trackID)
    }

    package func send(_ event: LifecycleEvent) {
        guard let step = Lifecycle.next(lifecycle, event) else { return }
        for command in step.commands { run(command) }
        lifecycle = step.state
        show()
    }

    func setStream(_ stream: StreamState) {
        guard stream != self.stream else { return }
        self.stream = stream
        show()
    }

    func reset() {
        send(.signedOut)
        setStream(.connecting)
    }

    private func show() {
        let shown = DownloadsState(items: lifecycle.shown, isCutOff: stream == .down)
        if shown != state { state = shown }
    }

    private func run(_ command: TimerCommand) {
        switch command {
        case .stop(let trackID):
            cancel(trackID)
        case .stopAll:
            for stop in timers.values { stop() }
            timers.removeAll()
        case .start(let trackID, let milliseconds):
            cancel(trackID)
            timers[trackID] = scheduler.after(milliseconds: milliseconds) { [weak self] in
                self?.timers[trackID] = nil
                self?.send(.timeUp(trackID))
            }
        }
    }

    private func cancel(_ trackID: TrackID) {
        timers.removeValue(forKey: trackID)?()
    }
}
