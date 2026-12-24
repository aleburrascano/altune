enum SessionTimer {
    case libraryRefresh
    case statusRound
    case interruptedNotice
}

@MainActor
struct SessionParts {
    let store: DownloadsStore
    let acquisition: any AcquisitionPort
    let hooks: DownloadHooks
    let life: Lifetime<SessionTimer>

    var refresh: LibraryRefresh {
        LibraryRefresh(life: life, onLibraryChanged: hooks.onLibraryChanged)
    }
}

@MainActor
final class Session {
    private static let noticeDelayMilliseconds = 3_000

    private let deps: DownloadsService.Dependencies
    private let parts: SessionParts
    private lazy var stream: EventStream = EventStream(
        deps.stream,
        listener: EventStream.Listener(
            onFrame: { [weak self] in self?.heard($0) },
            onState: { [weak self] in self?.streamIs($0) },
            onEventsLost: { [weak self] in self?.checks.eventsLost() },
            warn: deps.warn))
    private lazy var checks: StatusChecks = StatusChecks(parts) { [weak self] report, trackID in
        self?.changes.checked(report, about: trackID)
    }
    private lazy var running: RunningList = RunningList(parts) { [weak self] in
        self?.checks.trackChanged($0)
    }
    private lazy var changes = TrackChanges(parts: parts, checks: checks, running: running)
    private lazy var retries: Retries = Retries(parts) { [weak self] in
        self?.checks.trackChanged($0)
    }

    init(_ deps: DownloadsService.Dependencies, store: DownloadsStore) {
        self.deps = deps
        parts = SessionParts(
            store: store, acquisition: deps.acquisition, hooks: deps.hooks,
            life: Lifetime(timers: deps.stream.timers))
    }

    func start() {
        stream.start()
    }

    func pause() {
        stream.stop()
        checks.pause()
        parts.life.stop(.libraryRefresh)
        parts.life.stop(.interruptedNotice)
    }

    func resume() {
        stream.resume()
        checks.resume()
    }

    func end() {
        stream.stop()
        parts.life.end()
    }

    func retry(_ trackID: TrackID) async -> RetryOutcome {
        running.retried(trackID)
        return await retries.retry(trackID)
    }

    private func heard(_ frame: ServerFrame) {
        switch Signal(frame) {
        case .unknown: deps.warn("ignored an unknown \(frame.event) frame")
        case .ignored: break
        case .eventsLost: checks.eventsLost()
        case .library: parts.refresh.ask()
        case .news(let trackID, let news, let attempt):
            changes.heard(news, of: attempt, about: trackID)
        }
    }

    private func streamIs(_ state: StreamState) {
        switch state {
        case .connecting:
            parts.store.setCutOff(false)
            planNotice()
        case .down:
            planNotice()
        case .live:
            parts.life.stop(.interruptedNotice)
            parts.store.setCutOff(false)
            running.ask()
        }
    }

    private func planNotice() {
        guard !parts.life.has(.interruptedNotice) else { return }
        let store = parts.store
        parts.life.after(.interruptedNotice, milliseconds: Self.noticeDelayMilliseconds) {
            store.setCutOff(true)
        }
    }
}
