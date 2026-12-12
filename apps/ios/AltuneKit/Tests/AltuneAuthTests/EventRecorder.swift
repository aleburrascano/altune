import AltuneAuth
import AltuneShared
import AltuneTelemetry
import Foundation

final class FlushSnapshot: @unchecked Sendable {
    private let lock = NSLock()
    private var taken: (types: [EventType], signedIn: Bool)?

    var types: [EventType]? { lock.withLock { taken?.types } }
    var signedIn: Bool? { lock.withLock { taken?.signedIn } }

    func take(types: [EventType], signedIn: Bool) {
        lock.withLock { taken = (types, signedIn) }
    }
}

final class EventRecorder: @unchecked Sendable {
    private let lock = NSLock()
    private var items: [ClientEvent] = []
    private var issued = 0
    private var flushHook: (@Sendable () async -> Void)?
    private var order: [String] = []

    func onFlush(_ hook: @escaping @Sendable () async -> Void) {
        lock.withLock { flushHook = hook }
    }

    var sequence: [String] {
        lock.withLock { order }
    }

    func telemetry(clock: any MonotonicClock) -> AccountTelemetry {
        AccountTelemetry(
            clock: clock,
            newCorrelationID: { self.nextID() },
            send: { self.append($0) },
            flush: {
                let hook = self.lock.withLock { self.flushHook }
                await hook?()
            },
            owner: { userID in self.lock.withLock { self.order.append("owner:\(userID)") } })
    }

    func begin<Start: JourneyStart>(
        _ make: (JourneyEnv) -> StartedJourney<Start>,
        clock: any MonotonicClock
    ) -> Journey<Start> {
        let started = make(JourneyEnv(clock: clock, newCorrelationID: { self.nextID() }))
        append(started.event)
        return started.journey
    }

    var events: [ClientEvent] {
        lock.withLock { items }
    }

    var types: [EventType] {
        events.map(\.type)
    }

    func events(_ type: EventType) -> [ClientEvent] {
        events.filter { $0.type == type }
    }

    func only(_ type: EventType) -> ClientEvent? {
        let found = events(type)
        return found.count == 1 ? found[0] : nil
    }

    func payloadValue(_ type: EventType, _ key: String) -> JSONValue? {
        only(type)?.payload?[key]
    }

    func append(_ event: ClientEvent) {
        lock.withLock {
            items.append(event)
            order.append("\(event.type)")
        }
    }

    private func nextID() -> String {
        lock.withLock {
            issued += 1
            return "journey-\(issued)"
        }
    }
}
