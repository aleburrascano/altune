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

public protocol JourneyStart: Sendable {
    static var eventType: EventType { get }
}

public final class Journey<Start: JourneyStart>: @unchecked Sendable {
    public let correlationID: String
    private let clock: any MonotonicClock
    private let startedAtMs: Int
    private let lock = NSLock()
    private var ended = false

    init(env: JourneyEnv) {
        correlationID = env.newCorrelationID()
        clock = env.clock
        startedAtMs = env.clock.nowMs()
    }

    func finish() -> Int? {
        lock.lock()
        defer { lock.unlock() }
        if ended { return nil }
        ended = true
        return max(0, clock.nowMs() - startedAtMs)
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
