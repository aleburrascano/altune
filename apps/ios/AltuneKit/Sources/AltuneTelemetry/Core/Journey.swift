import AltuneShared
import Foundation

public struct JourneyEnv: Sendable {
    let clock: any MonotonicClock
    let newCorrelationID: @Sendable () -> String

    public init(clock: any MonotonicClock, newCorrelationID: @escaping @Sendable () -> String) {
        self.clock = clock
        self.newCorrelationID = newCorrelationID
    }

    public func continuing<Start: JourneyStart>(_ journey: Journey<Start>) -> JourneyEnv {
        let id = journey.correlationID
        return JourneyEnv(clock: clock, newCorrelationID: { id })
    }
}

public struct NoJourneyStep: RawRepresentable, Sendable {
    public let rawValue: String

    public init?(rawValue: String) {
        nil
    }
}

public protocol JourneyStart: Sendable {
    associatedtype Step: RawRepresentable & Sendable = NoJourneyStep where Step.RawValue == String
    static var eventType: EventType { get }
}

public final class Journey<Start: JourneyStart>: @unchecked Sendable {
    public let correlationID: String
    private let clock: any MonotonicClock
    private let startedAtMs: Int
    private let lock = NSLock()
    private var ended = false
    private var steps: [String: Int] = [:]

    init(env: JourneyEnv) {
        correlationID = env.newCorrelationID()
        clock = env.clock
        startedAtMs = env.clock.nowMs()
    }

    private init(correlationID: String, clock: any MonotonicClock, startedAtMs: Int) {
        self.correlationID = correlationID
        self.clock = clock
        self.startedAtMs = startedAtMs
    }

    public func fork() -> Journey<Start> {
        Journey(correlationID: correlationID, clock: clock, startedAtMs: startedAtMs)
    }

    func finish() -> Int? {
        lock.lock()
        defer { lock.unlock() }
        if ended { return nil }
        ended = true
        return max(0, clock.nowMs() - startedAtMs)
    }

    func withSteps(_ event: ClientEvent, limits: [String: Int]) -> ClientEvent {
        lock.lock()
        defer { lock.unlock() }
        var stamped = event
        var body = event.payload ?? [:]
        for (step, limit) in limits where body[step] == nil {
            if let elapsed = steps[step] { body[step] = .int(min(elapsed, limit)) }
        }
        stamped.payload = body.isEmpty ? nil : body
        return stamped
    }

    public func timed<Result>(
        _ step: Start.Step,
        _ operation: () throws -> Result
    ) rethrows -> Result {
        let startedAtMs = clock.nowMs()
        defer { record(step.rawValue, since: startedAtMs) }
        return try operation()
    }

    public func timed<Result>(
        _ step: Start.Step,
        _ operation: () async throws -> Result
    ) async rethrows -> Result {
        let startedAtMs = clock.nowMs()
        defer { record(step.rawValue, since: startedAtMs) }
        return try await operation()
    }

    private func record(_ step: String, since startedAtMs: Int) {
        lock.lock()
        defer { lock.unlock() }
        steps[step] = max(0, clock.nowMs() - startedAtMs)
    }

    public func startTimer(_ step: Start.Step) -> @Sendable () -> Void {
        let startedAtMs = clock.nowMs()
        return { [self] in record(step.rawValue, since: startedAtMs) }
    }

    public func scope<Result>(
        _ operation: () async throws -> Result
    ) async rethrows -> Result {
        try await CorrelationScope.run(correlationID, operation: operation)
    }
}

public struct StartedJourney<Start: JourneyStart>: Sendable {
    public let journey: Journey<Start>
    public let event: ClientEvent
}
