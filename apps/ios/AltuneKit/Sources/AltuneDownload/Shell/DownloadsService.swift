import Foundation

/// Follows the server's event stream for one signed-in account. It feeds the live bar, asks the
/// app to refresh the library, tells it when a track's audio was replaced, and retries a failed
/// download. `connect` starts it and `disconnect` ends it and clears everything, so the next
/// account starts clean.
@MainActor
public final class DownloadsService {
    public struct Dependencies: Sendable {
        public let stream: EventStream.Dependencies
        public let acquisition: any AcquisitionPort
        public let onLibraryChanged: @MainActor @Sendable () -> Void
        public let onAudioReplaced: @MainActor @Sendable (String) -> Void
        /// Where the stream's refusals, silences and unreadable or unknown frames are logged.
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

    /// Frames of one burst share one refresh, this long after the first.
    public static let libraryRefreshDelayMilliseconds = 300.0

    public let store: DownloadsStore

    private let deps: Dependencies
    private var stream: EventStream?
    private var cancelRefresh: (@MainActor () -> Void)?
    private var retrying: [String: Task<RetryOutcome, Never>] = [:]
    private var session = 0
    private var isPaused = false

    public init(_ deps: Dependencies) {
        self.deps = deps
        self.store = DownloadsStore(scheduler: deps.stream.scheduler)
    }

    public func connect() {
        guard stream == nil else { return }
        let stream = EventStream(
            deps.stream,
            onFrame: { [weak self] in self?.handle($0) },
            onState: { [weak self] in self?.store.setStream($0) },
            warn: deps.warn
        )
        self.stream = stream
        stream.start()
    }

    /// The app left the foreground: the connection and the refresh timer stop, the bar and the
    /// position in the stream stay.
    public func pause() {
        guard let stream, !isPaused else { return }
        stream.stop()
        isPaused = true
        cancelRefresh?()
        cancelRefresh = nil
    }

    /// The app is back. After a pause the stream reopens from the last frame seen and the
    /// library is refreshed once, because it may have changed while away. With no stream yet
    /// (the shell appeared in the background) it connects fresh. Otherwise it does nothing.
    public func resume() {
        guard stream != nil else { return connect() }
        guard isPaused else { return }
        isPaused = false
        stream?.start(resuming: true)
        refreshLibrary()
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

    /// Asks the server to restart a failed track. A second call for the same track while one is
    /// running shares its answer, so one tap never sends two retries.
    public func retry(trackID: String) async -> RetryOutcome {
        if let running = retrying[trackID] { return await running.value }
        let acquisition = deps.acquisition
        let task = Task { await acquisition.retry(trackID: trackID) }
        let mine = session
        retrying[trackID] = task
        let outcome = await task.value
        // `disconnect` ends the session: the account is gone, so the answer changes nothing.
        guard mine == session else { return outcome }
        retrying[trackID] = nil
        switch outcome {
        case .started:
            store.send(.retried(trackID: trackID))
            refreshLibrary()
        case .refused:
            store.send(.retryRefused(trackID: trackID))
        }
        return outcome
    }

    private func handle(_ frame: ServerFrame) {
        let signal = Signals.of(frame)
        if !signal.recognised { deps.warn("ignored an unknown \(frame.event) frame") }
        if let lifecycle = signal.lifecycle { store.send(lifecycle) }
        if let trackID = signal.audioReplacedTrackID { deps.onAudioReplaced(trackID) }
        if signal.libraryChanged { refreshLibrary() }
    }

    private func refreshLibrary() {
        guard cancelRefresh == nil else { return }
        cancelRefresh = deps.stream.scheduler.after(
            milliseconds: Self.libraryRefreshDelayMilliseconds
        ) { [weak self] in
            self?.cancelRefresh = nil
            self?.deps.onLibraryChanged()
        }
    }
}
