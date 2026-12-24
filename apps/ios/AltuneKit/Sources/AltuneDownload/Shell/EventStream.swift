import AltuneShared
import Foundation

@MainActor
public final class EventStream {
    public struct Dependencies: Sendable {
        public let opener: any StreamOpener
        public let timers: any Timers
        public let random: @Sendable () -> Double
        public let now: @Sendable () -> Date

        public init(
            opener: any StreamOpener,
            timers: any Timers,
            random: @escaping @Sendable () -> Double,
            now: @escaping @Sendable () -> Date
        ) {
            self.opener = opener
            self.timers = timers
            self.random = random
            self.now = now
        }
    }

    private let deps: Dependencies
    private let onFrame: @MainActor (ServerFrame) -> Void
    private let onState: @MainActor (StreamState) -> Void
    private let warn: @MainActor (String) -> Void

    private enum Link {
        case stopped
        case connecting
        case live
    }

    private var link = Link.stopped
    private var generation = 0
    private var attempt = 0
    private var lastEventID = ""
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

    public func start(resuming: Bool = false) {
        guard link == .stopped else { return }
        link = .connecting
        generation += 1
        attempt = 0
        if !resuming { lastEventID = "" }
        onState(.connecting)
        connect()
    }

    public func stop() {
        link = .stopped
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
        cancelTimer = deps.timers.after(milliseconds: Int(milliseconds.rounded()), run)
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
            if link != .stopped && !Task.isCancelled { warn("the event stream failed: \(error)") }
        }
        guard mine == generation else { return }
        reconnect(after: minimum)
    }

    private func read(_ chunks: AsyncThrowingStream<String, any Error>) async throws {
        var buffer = ""
        for try await chunk in chunks {
            if link == .stopped || Task.isCancelled { return }
            attempt = 0
            if link != .live {
                link = .live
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
        guard link != .stopped else { return }
        link = .connecting
        onState(.down)
        let delay = StreamTiming.reconnectDelayMilliseconds(
            attempt: attempt, minimumMilliseconds: minimum, random: deps.random())
        attempt += 1
        arm(delay) { [weak self] in
            self?.connect()
        }
    }
}
