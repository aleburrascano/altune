import AltuneShared
import Foundation

actor TelemetrySession {
    private let clock: any WallClock
    private let monotonic: any MonotonicClock
    private let entropy: any TelemetryEntropy
    private var id: String
    private var lastActivityMs: Int

    init(clock: any WallClock, monotonic: any MonotonicClock, entropy: any TelemetryEntropy) {
        self.clock = clock
        self.monotonic = monotonic
        self.entropy = entropy
        id = SessionRules.makeID(nowMs: Self.ms(clock.now()), random: entropy.random())
        lastActivityMs = monotonic.nowMs()
    }

    func current() -> String {
        let now = monotonic.nowMs()
        if SessionRules.rotates(lastActivityMs: lastActivityMs, nowMs: now) { start(at: now) }
        lastActivityMs = now
        return id
    }

    func restart() {
        start(at: monotonic.nowMs())
    }

    private func start(at now: Int) {
        id = SessionRules.makeID(nowMs: Self.ms(clock.now()), random: entropy.random())
        lastActivityMs = now
    }

    private static func ms(_ date: Date) -> Int {
        Int((date.timeIntervalSince1970 * 1_000).rounded())
    }
}

public final class Telemetry: Sendable {
    private let session: TelemetrySession
    private let outbox: Outbox
    private let errors: ClientErrorReporter
    public let journeys: JourneyEnv

    public init(
        clock: any WallClock,
        monotonic: any MonotonicClock,
        entropy: any TelemetryEntropy,
        sender: any EventSender,
        store: any OutboxStore,
        log: any TelemetryLog,
        appVersion: String,
        persistWindowMs: Int = OutboxPersistence.windowMs
    ) {
        let session = TelemetrySession(clock: clock, monotonic: monotonic, entropy: entropy)
        let outbox = Outbox(
            clock: clock, monotonic: monotonic, entropy: entropy, sender: sender, store: store,
            log: log, persistWindowMs: persistWindowMs)
        self.session = session
        self.outbox = outbox
        journeys = JourneyEnv(clock: monotonic, newCorrelationID: { entropy.newID() })
        errors = ClientErrorReporter(
            clock: clock, monotonic: monotonic, appVersion: appVersion
        ) { event in
            await outbox.enqueue(event) { await session.current() }
        }
    }

    public func record(_ event: ClientEvent) async {
        await outbox.enqueue(event) { await session.current() }
    }

    public func record(_ event: ClientEvent?) async {
        guard let event else { return }
        await record(event)
    }

    public func begin<Start: JourneyStart>(
        _ make: (JourneyEnv) -> StartedJourney<Start>
    ) async -> Journey<Start> {
        let started = make(journeys)
        await record(started.event)
        return started.journey
    }

    public func recordScreenView(_ screen: Screen) async {
        await record(ClientEvent.screenView(screen))
    }

    public func reportClientError(_ error: any Error, source: ClientErrorSource) async {
        await errors.report(ErrorFacts(error), kind: ClientErrors.kind(of: error), source: source)
    }

    public func reportClientError(
        _ facts: ErrorFacts,
        source: ClientErrorSource
    ) async {
        await errors.report(facts, kind: .failure, source: source)
    }

    public func setOwner(_ userID: String?) async {
        await outbox.setOwner(userID)
    }

    public func signOut() async {
        await outbox.clear()
        await session.restart()
    }

    public func flush() async {
        await outbox.flush()
    }

    public func dispose() async {
        await errors.dispose()
        await outbox.dispose()
    }
}
