import AltuneShared
import Foundation

@MainActor
package final class EventStream {
    package struct Dependencies: Sendable {
        let opener: any StreamOpener
        let timers: any Timers
        let random: @Sendable () -> Double
        let now: @Sendable () -> Date

        package init(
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

    package struct Listener {
        let onFrame: @MainActor (ServerFrame) -> Void
        let onState: @MainActor (StreamState) -> Void
        let onEventsLost: @MainActor () -> Void
        let warn: @MainActor (String) -> Void

        package init(
            onFrame: @escaping @MainActor (ServerFrame) -> Void,
            onState: @escaping @MainActor (StreamState) -> Void,
            onEventsLost: @escaping @MainActor () -> Void,
            warn: @escaping @MainActor (String) -> Void
        ) {
            self.onFrame = onFrame
            self.onState = onState
            self.onEventsLost = onEventsLost
            self.warn = warn
        }
    }

    private typealias Connection = Task<Void, Never>

    private enum Link {
        case stopped
        case opening(Connection, errors: Int)
        case live(Connection)
        case waiting(errors: Int)

        var connection: Connection? {
            switch self {
            case .opening(let connection, _), .live(let connection): connection
            case .stopped, .waiting: nil
            }
        }

        var errors: Int {
            switch self {
            case .opening(_, let errors), .waiting(let errors): errors
            case .stopped, .live: 0
            }
        }
    }

    private enum Timer {
        case nextStep
    }

    private struct Ending {
        let reason: String?
        var waitMilliseconds = 0.0
    }

    private let deps: Dependencies
    private let listener: Listener
    private let life: Lifetime<Timer>
    private var link = Link.stopped
    private var lastEventID = EventID.none

    package init(_ deps: Dependencies, listener: Listener) {
        self.deps = deps
        self.listener = listener
        life = Lifetime(timers: deps.timers)
    }

    package func start() {
        begin(from: .none)
    }

    package func resume() {
        begin(from: lastEventID)
    }

    package func stop() {
        link.connection?.cancel()
        link = .stopped
        life.stop(.nextStep)
    }

    private func begin(from eventID: EventID) {
        guard case .stopped = link else { return }
        lastEventID = eventID
        connect(errors: 0)
        listener.onState(.connecting)
    }

    private func connect(errors: Int) {
        let connection = Connection { [weak self] in
            await self?.follow()
        }
        link = .opening(connection, errors: errors)
        expectSound()
    }

    private func follow() async {
        guard !Task.isCancelled else { return }
        let ending = await openAndRead()
        guard !Task.isCancelled else { return }
        reconnect(after: ending)
    }

    private func openAndRead() async -> Ending {
        do {
            switch try await deps.opener.open(StreamRequest(lastEventID: lastEventID)) {
            case .refused(let status, let retryAfter):
                return Ending(
                    reason: "was refused (status \(status))",
                    waitMilliseconds: StreamTiming.retryAfterMilliseconds(
                        header: retryAfter, now: deps.now()))
            case .open(let chunks):
                try await read(chunks)
                return Ending(reason: nil)
            }
        } catch {
            return Ending(reason: "failed (\(error))")
        }
    }

    private func read(_ chunks: AsyncThrowingStream<String, any Error>) async throws {
        var parser = FrameParser()
        for try await chunk in chunks {
            guard !Task.isCancelled else { return }
            heard()
            for block in parser.read(chunk) {
                guard !Task.isCancelled else { return }
                lastEventID = block.lastEventID(after: lastEventID)
                deliver(block)
            }
        }
    }

    private func expectSound() {
        life.after(.nextStep, milliseconds: StreamTiming.silenceLimitMilliseconds) { [weak self] in
            self?.goneQuiet()
        }
    }

    private func goneQuiet() {
        link.connection?.cancel()
        reconnect(after: Ending(reason: "went quiet"))
    }

    private func heard() {
        expectSound()
        guard case .opening(let connection, let errors) = link else { return }
        link = .live(connection)
        listener.onState(.live)
        if errors > 0 && lastEventID == .none { listener.onEventsLost() }
    }

    private func deliver(_ block: ParsedBlock) {
        switch block {
        case .frame(let frame):
            listener.onFrame(frame)
        case .malformed(let id, let event, let utf16Count):
            drop(event, id, because: "its payload of \(utf16Count) characters cannot be read")
        case .tooLong(let id, let event):
            drop(
                event, id,
                because: "it has \(FrameParser.tooLongUTF16Count) characters or more")
        }
    }

    private func drop(_ event: String, _ id: EventID, because reason: String) {
        let name =
            id == .none ? "a \(event) frame with no id" : "the \(event) frame \(id.value)"
        listener.warn("dropped \(name): \(reason)")
        listener.onEventsLost()
    }

    private func reconnect(after ending: Ending) {
        let errors = link.errors
        if let reason = ending.reason {
            listener.warn("the event stream \(reason); reconnecting (attempt \(errors + 1))")
        }
        let delayMilliseconds = StreamTiming.reconnectDelayMilliseconds(
            attempt: errors, minimumMilliseconds: ending.waitMilliseconds, random: deps.random())
        link = .waiting(errors: errors + 1)
        life.after(.nextStep, milliseconds: Int(delayMilliseconds.rounded())) { [weak self] in
            self?.connect(errors: errors + 1)
        }
        listener.onState(.down)
    }
}
