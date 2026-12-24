import AltuneShared
import Observation

public struct DownloadsState: Equatable, Sendable {
    public let lifecycle: LifecycleState
    public let stream: StreamState

    static let initial = DownloadsState(lifecycle: .empty, stream: .connecting)
}

@MainActor
@Observable
public final class DownloadsStore {
    public private(set) var state = DownloadsState.initial

    @ObservationIgnored private let scheduler: any Timers
    @ObservationIgnored private var timers: [String: @MainActor () -> Void] = [:]

    public init(scheduler: any Timers) {
        self.scheduler = scheduler
    }

    public func send(_ event: LifecycleEvent) {
        guard let step = Lifecycle.next(state.lifecycle, event) else { return }
        for command in step.commands { run(command) }
        state = DownloadsState(lifecycle: step.state, stream: state.stream)
    }

    public func setStream(_ stream: StreamState) {
        guard stream != state.stream else { return }
        state = DownloadsState(lifecycle: state.lifecycle, stream: stream)
    }

    public func reset() {
        send(.signedOut)
        state = .initial
    }

    private func run(_ command: TimerCommand) {
        switch command {
        case .clear(let trackID):
            cancel(trackID)
        case .clearAll:
            for stop in timers.values { stop() }
            timers.removeAll()
        case .start(let trackID, let timer, let milliseconds):
            cancel(trackID)
            timers[trackID] = scheduler.after(milliseconds: milliseconds) { [weak self] in
                self?.timers[trackID] = nil
                self?.send(.timer(trackID: trackID, kind: timer))
            }
        }
    }

    private func cancel(_ trackID: String) {
        timers.removeValue(forKey: trackID)?()
    }
}
