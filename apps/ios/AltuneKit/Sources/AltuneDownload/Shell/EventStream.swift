import Foundation

/// Keeps one event stream open for as long as it is started: parses its frames, reconnects with
/// backoff and `Last-Event-ID`, waits at least as long as `Retry-After` asks, and treats 60
/// seconds of silence as a dead connection.
@MainActor
public final class EventStream {
    public struct Dependencies: Sendable {
        public let opener: any StreamOpener
        public let scheduler: any Scheduler
        public let random: @Sendable () -> Double
        public let now: @Sendable () -> Date

        public init(
            opener: any StreamOpener,
            scheduler: any Scheduler,
            random: @escaping @Sendable () -> Double,
            now: @escaping @Sendable () -> Date
        ) {
            self.opener = opener
            self.scheduler = scheduler
            self.random = random
            self.now = now
        }
    }

    private let deps: Dependencies
    private let onFrame: @MainActor (ServerFrame) -> Void
    private let onState: @MainActor (StreamState) -> Void
    private let warn: @MainActor (String) -> Void

    private var stopped = true
    /// Counts `start` calls, so a connection left over from before a `stop` cannot reconnect
    /// the stream that was started after it.
    private var generation = 0
    private var attempt = 0
    private var lastEventID = ""
    private var live = false
    private var cancelTimer: @MainActor () -> Void = {}
    private var connection: Task<Void, Never>?

    public init(
        _ deps: Dependencies,
        onFrame: @escaping @MainActor (ServerFrame) -> Void,
        onState: @escaping @MainActor (StreamState) -> Void,
        warn: @escaping @MainActor (String) -> Void = { _ in }
    ) {
        self.deps = deps
        self.onFrame = onFrame
        self.onState = onState
        self.warn = warn
    }

    /// Opens the stream. A fresh start forgets the last frame seen; `resuming` keeps it, so the
    /// server replays what was missed while the stream was stopped.
    public func start(resuming: Bool = false) {
        guard stopped else { return }
        stopped = false
        generation += 1
        attempt = 0
        if !resuming { lastEventID = "" }
        live = false
        onState(.connecting)
        connect()
    }

    public func stop() {
        stopped = true
        cancelTimer()
        cancelTimer = {}
        connection?.cancel()
        connection = nil
    }

    private func connect() {
        connection = Task { [weak self] in
            await self?.runOnce()
        }
    }

    private func arm(_ milliseconds: Double, _ run: @escaping @MainActor () -> Void) {
        cancelTimer()
        cancelTimer = deps.scheduler.after(milliseconds: milliseconds, run)
    }

    private func armSilence() {
        arm(Double(StreamTiming.silenceLimitMilliseconds)) { [weak self] in
            self?.goneQuiet()
        }
    }

    private func goneQuiet() {
        warn("the event stream went quiet; reconnecting")
        connection?.cancel()
    }

    private func runOnce() async {
        let mine = generation
        var minimum = 0.0
        armSilence()
        do {
            switch try await deps.opener.open(StreamRequest(lastEventID: lastEventID)) {
            case .refused(let status, let retryAfter):
                minimum = StreamTiming.retryAfterMilliseconds(header: retryAfter, now: deps.now())
                warn("the event stream was refused (status \(status))")
            case .open(let chunks):
                try await read(chunks)
            }
        } catch {
            if !stopped && !Task.isCancelled { warn("the event stream failed: \(error)") }
        }
        guard mine == generation else { return }
        reconnect(after: minimum)
    }

    private func read(_ chunks: AsyncThrowingStream<String, any Error>) async throws {
        var buffer = ""
        for try await chunk in chunks {
            if stopped || Task.isCancelled { return }
            attempt = 0
            if !live {
                live = true
                onState(.live)
            }
            armSilence()
            let parsed = FrameParser.parse(buffer: buffer, chunk: chunk, lastEventID: lastEventID)
            buffer = parsed.remainder
            lastEventID = parsed.lastEventID
            parsed.blocks.forEach(deliver)
        }
    }

    private func deliver(_ block: ParsedBlock) {
        switch block {
        case .frame(let frame):
            onFrame(frame)
        case .malformed(_, let event, let length):
            warn("dropped a frame with an unreadable payload (\(event), \(length) chars)")
        }
    }

    private func reconnect(after minimum: Double) {
        guard !stopped else { return }
        live = false
        onState(.down)
        let delay = StreamTiming.reconnectDelayMilliseconds(
            attempt: attempt, minimumMilliseconds: minimum, random: deps.random())
        attempt += 1
        arm(delay) { [weak self] in
            self?.connect()
        }
    }
}
