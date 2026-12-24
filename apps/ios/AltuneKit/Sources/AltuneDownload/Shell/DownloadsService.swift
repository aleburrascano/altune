import Foundation

@MainActor
public final class DownloadsService {
    public struct Dependencies: Sendable {
        public let stream: EventStream.Dependencies
        public let acquisition: any AcquisitionPort
        public let onLibraryChanged: @MainActor @Sendable () -> Void
        public let onAudioReplaced: @MainActor @Sendable (String) -> Void
        public let warn: @MainActor @Sendable (String) -> Void

        public init(
            stream: EventStream.Dependencies,
            acquisition: any AcquisitionPort,
            onLibraryChanged: @escaping @MainActor @Sendable () -> Void,
            onAudioReplaced: @escaping @MainActor @Sendable (String) -> Void,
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
    public var onSettled: (@MainActor (ServerStatus) -> Void)?
    public var onStateChanged: (@MainActor (StateSource) -> @MainActor (Bool) -> Void)?

    private let deps: Dependencies
    private var stream: EventStream?
    private var cancelRefresh: (@MainActor () -> Void)?
    private var retrying: [String: Task<RetryOutcome, Never>] = [:]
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

    public func retry(trackID: String) async -> RetryOutcome {
        if let running = retrying[trackID] { return await running.value }
        store.send(.retrySent(trackID: trackID))
        let acquisition = deps.acquisition
        let task = Task { await acquisition.retry(trackID: trackID) }
        let mine = session
        retrying[trackID] = task
        let outcome = await task.value
        guard mine == session else { return outcome }
        retrying[trackID] = nil
        switch outcome {
        case .started:
            store.send(.retried(trackID: trackID))
            refreshLibrary()
        case .refused(let refusal):
            store.send(.retryRefused(trackID: trackID, refusal: refusal))
            if refusal.isSongGone { refreshLibrary() }
        }
        return outcome
    }

    public func dismiss(trackID: String) {
        store.send(.dismissed(trackID: trackID))
    }

    public func clearFailed() {
        store.send(.failedCleared)
    }

    @discardableResult
    public func check(trackID: String) async -> StatusOutcome {
        let acquisition = deps.acquisition
        let mine = session
        let outcome = await acquisition.status(trackID: trackID)
        guard mine == session else { return outcome }
        if case .reported(let reported) = outcome, let lifecycle = reported.lifecycle {
            onSettled?(reported)
            apply(lifecycle, source: .poll)
            refreshLibrary()
        }
        return outcome
    }

    private func apply(_ lifecycle: LifecycleEvent, source: StateSource) {
        let trackID: String
        let expected: Phase
        switch lifecycle {
        case .started(let id, _): (trackID, expected) = (id, .finding)
        case .completed(let id): (trackID, expected) = (id, .finishing)
        case .failed(let id): (trackID, expected) = (id, .failed)
        default: return store.send(lifecycle)
        }
        let shown = onStateChanged?(source)
        store.send(lifecycle)
        shown?(store.state.lifecycle.entries[trackID]?.phase.confirms(expected) == true)
    }

    private func recheckRunning() {
        let running = store.state.lifecycle.items.filter { !$0.phase.isSettled }.map(\.trackID)
        for trackID in running {
            Task { await check(trackID: trackID) }
        }
    }

    private func handle(_ frame: ServerFrame) {
        let signal = Signals.of(frame)
        if !signal.recognised { deps.warn("ignored an unknown \(frame.event) frame") }
        if let lifecycle = signal.lifecycle {
            apply(lifecycle, source: .sse)
            reportSettled(lifecycle)
        }
        if let trackID = signal.audioReplacedTrackID { deps.onAudioReplaced(trackID) }
        if signal.libraryChanged { refreshLibrary() }
    }

    private func reportSettled(_ lifecycle: LifecycleEvent) {
        guard onSettled != nil else { return }
        let trackID: String
        switch lifecycle {
        case .completed(let id), .failed(let id): trackID = id
        default: return
        }
        let acquisition = deps.acquisition
        let mine = session
        Task {
            guard case .reported(let reported) = await acquisition.status(trackID: trackID),
                mine == session, reported.lifecycle != nil
            else { return }
            onSettled?(reported)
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
