import AltuneShared
import AltuneTelemetry
import Foundation

public final class AccountEventRelay: @unchecked Sendable {
    private let lock = NSLock()
    private var send: (@Sendable (ClientEvent) -> Void)?
    private var flush: @Sendable () async -> Void = {}
    private var owner: @Sendable (String) -> Void = { _ in }
    private var waiting: [ClientEvent] = []

    public init() {}

    public func bind(
        _ send: @escaping @Sendable (ClientEvent) -> Void,
        flush: @escaping @Sendable () async -> Void = {},
        owner: @escaping @Sendable (String) -> Void = { _ in }
    ) {
        lock.lock()
        self.send = send
        self.flush = flush
        self.owner = owner
        let held = waiting
        waiting = []
        lock.unlock()
        for event in held { send(event) }
    }

    func flushed() async {
        let flush = lock.withLock { self.flush }
        await flush()
    }

    func adoptOwner(_ userID: String) {
        let owner = lock.withLock { self.owner }
        owner(userID)
    }

    func relay(_ event: ClientEvent) {
        lock.lock()
        guard let send else {
            waiting.append(event)
            lock.unlock()
            return
        }
        lock.unlock()
        send(event)
    }
}

private final class ResumeOnce: @unchecked Sendable {
    private let lock = NSLock()
    private var continuation: CheckedContinuation<Void, Never>?

    init(_ continuation: CheckedContinuation<Void, Never>) {
        self.continuation = continuation
    }

    func resume() {
        let taken = lock.withLock {
            let held = continuation
            continuation = nil
            return held
        }
        taken?.resume()
    }
}

public struct AccountTelemetry: Sendable {
    private let clock: any MonotonicClock
    private let journeys: JourneyEnv
    private let send: @Sendable (ClientEvent) -> Void
    private let flushOutbox: @Sendable () async -> Void
    private let ownerKnown: @Sendable (String) -> Void

    public init(
        clock: any MonotonicClock,
        newCorrelationID: @escaping @Sendable () -> String,
        send: @escaping @Sendable (ClientEvent) -> Void,
        flush: @escaping @Sendable () async -> Void = {},
        owner: @escaping @Sendable (String) -> Void = { _ in }
    ) {
        self.clock = clock
        self.journeys = JourneyEnv(clock: clock, newCorrelationID: newCorrelationID)
        self.send = send
        self.flushOutbox = flush
        self.ownerKnown = owner
    }

    public init(relay: AccountEventRelay, clock: any MonotonicClock = SystemMonotonicClock()) {
        self.init(
            clock: clock,
            newCorrelationID: { UUID().uuidString.lowercased() },
            send: { relay.relay($0) },
            flush: { await relay.flushed() },
            owner: { relay.adoptOwner($0) })
    }

    func adoptOwner(_ userID: String) {
        ownerKnown(userID)
    }

    func flushed(within limit: Duration = .seconds(2)) async {
        let flush = flushOutbox
        await withCheckedContinuation { (continuation: CheckedContinuation<Void, Never>) in
            let once = ResumeOnce(continuation)
            Task {
                await flush()
                once.resume()
            }
            Task {
                try? await Task.sleep(for: limit)
                once.resume()
            }
        }
    }

    public static let silent = AccountTelemetry(
        clock: SystemMonotonicClock(),
        newCorrelationID: { UUID().uuidString.lowercased() },
        send: { _ in })

    func nowMs() -> Int {
        clock.nowMs()
    }

    func elapsedMs(since startedAtMs: Int) -> Int {
        max(0, clock.nowMs() - startedAtMs)
    }

    func record(_ event: ClientEvent?) {
        guard let event else { return }
        send(event)
    }

    func begin<Start: JourneyStart>(
        _ make: (JourneyEnv) -> StartedJourney<Start>
    ) -> Journey<Start> {
        let started = make(journeys)
        send(started.event)
        return started.journey
    }

    func sibling<Start: JourneyStart, Next: JourneyStart>(
        of journey: Journey<Start>,
        _ make: (JourneyEnv) -> StartedJourney<Next>
    ) -> Journey<Next> {
        make(journeys.continuing(journey)).journey
    }

    func failureShown(
        area: EventFailureShownArea,
        cause: FailureCause,
        matches: Bool
    ) {
        send(
            ClientEvent.buildFailureShown(
                area: area,
                cause: cause.eventCause,
                reasonMatchesCause: matches))
    }

    func failureShown(
        area: EventFailureShownArea,
        cause: FailureCause,
        message: String
    ) {
        failureShown(area: area, cause: cause, matches: cause.isWorded(by: message))
    }

    func failureShown(
        area: EventFailureShownArea,
        failure: AuthFailure,
        message: String
    ) {
        failureShown(area: area, cause: failure.cause, message: message)
    }
}

extension FailureCause {
    fileprivate var eventCause: EventFailureShownCause {
        switch self {
        case .invalidCredentials: return .invalidCredentials
        case .network: return .network
        case .rateLimited: return .rateLimited
        case .server: return .server
        case .lockedOut: return .lockedOut
        case .other: return .other
        }
    }
}
