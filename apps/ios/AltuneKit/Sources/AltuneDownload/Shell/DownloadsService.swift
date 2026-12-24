import Foundation

@MainActor
public final class DownloadsService {
    public struct Dependencies: Sendable {
        public let stream: EventStream.Dependencies
        public let acquisition: any AcquisitionPort
        public let onLibraryChanged: @MainActor @Sendable () -> Void
        public let onAudioReplaced: @MainActor @Sendable (TrackID) -> Void
        public let warn: @MainActor @Sendable (String) -> Void

        public init(
            stream: EventStream.Dependencies,
            acquisition: any AcquisitionPort,
            onLibraryChanged: @escaping @MainActor @Sendable () -> Void,
            onAudioReplaced: @escaping @MainActor @Sendable (TrackID) -> Void,
            warn: @escaping @MainActor @Sendable (String) -> Void = { _ in }
        ) {
            self.warn = warn
            self.stream = stream
            self.acquisition = acquisition
            self.onLibraryChanged = onLibraryChanged
            self.onAudioReplaced = onAudioReplaced
        }
    }

    public static let libraryRefreshDelayMilliseconds = 300

    public enum StateSource: Sendable {
        case sse
        case poll
    }

    public let store: DownloadsStore
    public var onSettled: (@MainActor (TrackID, EndReport) -> Void)?
    public var onStateChanged: (@MainActor (StateSource) -> @MainActor (Bool) -> Void)?

    private let deps: Dependencies
    private var stream: EventStream?
    private var cancelRefresh: (@MainActor () -> Void)?
    private var retrying: [TrackID: Task<RetryOutcome, Never>] = [:]
    private var session = 0
    private var isPaused = false

    public init(_ deps: Dependencies) {
        self.deps = deps
        self.store = DownloadsStore(scheduler: deps.stream.timers)
    }

    public func connect() {
        guard stream == nil else { return }
        let stream = EventStream(
            deps.stream,
            listener: EventStream.Listener(
                onFrame: { [weak self] in self?.handle($0) },
                onState: { [weak self] in self?.store.setStream($0) },
                onEventsLost: {},
                warn: deps.warn))
        self.stream = stream
        stream.start()
    }

    public func pause() {
        guard let stream, !isPaused else { return }
        stream.stop()
        isPaused = true
        cancelRefresh?()
        cancelRefresh = nil
    }

    public func resume() {
        guard stream != nil else { return connect() }
        guard isPaused else { return }
        isPaused = false
        stream?.resume()
        refreshLibrary()
        recheckRunning()
    }

    public func disconnect() {
        stream?.stop()
        stream = nil
        isPaused = false
        cancelRefresh?()
        cancelRefresh = nil
        for running in retrying.values { running.cancel() }
        retrying.removeAll()
        session += 1
        store.reset()
    }

    public func retry(trackID: TrackID) async -> RetryOutcome {
        if let running = retrying[trackID] { return await running.value }
        store.send(.retry(trackID, .sent))
        let acquisition = deps.acquisition
        let task = Task { await acquisition.retry(trackID: trackID.value) }
        let mine = session
        retrying[trackID] = task
        let outcome = await task.value
        guard mine == session else { return outcome }
        retrying[trackID] = nil
        switch outcome {
        case .started:
            store.send(.retry(trackID, .accepted))
            refreshLibrary()
        case .refused(let refusal):
            store.send(.retry(trackID, .refused(refusal)))
            if refusal.isSongGone { refreshLibrary() }
        }
        return outcome
    }

    public func dismiss(trackID: TrackID) {
        store.send(.dismissed(trackID))
    }

    public func clearFailed() {
        store.send(.failedCleared)
    }

    @discardableResult
    package func check(trackID: TrackID) async -> StatusReport {
        let acquisition = deps.acquisition
        let mine = session
        let report = await acquisition.status(trackID: trackID.value)
        guard mine == session else { return report }
        if case .ended(let end) = report { onSettled?(trackID, end) }
        if let news = report.news {
            apply(news, about: trackID, source: .poll)
            refreshLibrary()
        }
        return report
    }

    private func apply(_ news: TrackNews, about trackID: TrackID, source: StateSource) {
        guard let expected = news.reportedPhase else { return store.send(.news(trackID, news)) }
        let shown = onStateChanged?(source)
        store.send(.news(trackID, news))
        shown?(expected.isShown(by: store.row(trackID)?.phase))
    }

    private func recheckRunning() {
        for download in store.state.items where download.phase.isRunning {
            Task { await check(trackID: download.trackID) }
        }
    }

    private func handle(_ frame: ServerFrame) {
        let signal = Signal(frame)
        switch signal {
        case .unknown:
            deps.warn("ignored an unknown \(frame.event) frame")
        case .news(let trackID, let news):
            apply(news, about: trackID, source: .sse)
            reportSettled(news, about: trackID)
            if news == .completed { deps.onAudioReplaced(trackID) }
        case .ignored, .eventsLost, .library:
            break
        }
        if signal.changesLibrary { refreshLibrary() }
    }

    private func reportSettled(_ news: TrackNews, about trackID: TrackID) {
        guard onSettled != nil, news.announcedEnd != nil else { return }
        let acquisition = deps.acquisition
        let mine = session
        Task {
            guard case .ended(let end) = await acquisition.status(trackID: trackID.value),
                mine == session
            else { return }
            onSettled?(trackID, end)
        }
    }

    private func refreshLibrary() {
        guard cancelRefresh == nil else { return }
        cancelRefresh = deps.stream.timers.after(
            milliseconds: Self.libraryRefreshDelayMilliseconds
        ) { [weak self] in
            self?.cancelRefresh = nil
            self?.deps.onLibraryChanged()
        }
    }
}
