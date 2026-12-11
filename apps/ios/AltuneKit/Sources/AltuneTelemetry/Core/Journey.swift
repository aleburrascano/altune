import Foundation

public protocol JourneyClock: Sendable {
    func nowMs() -> Int
}

public struct JourneyEnv: Sendable {
    let clock: any JourneyClock
    let newCorrelationID: @Sendable () -> String

    public init(clock: any JourneyClock, newCorrelationID: @escaping @Sendable () -> String) {
        self.clock = clock
        self.newCorrelationID = newCorrelationID
    }
}

public protocol JourneyStart: Sendable {
    static var eventType: EventType { get }
}

public final class Journey<Start: JourneyStart>: @unchecked Sendable {
    public let correlationID: String
    private let clock: any JourneyClock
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
}

public struct StartedJourney<Start: JourneyStart>: Sendable {
    public let journey: Journey<Start>
    public let event: ClientEvent
}
