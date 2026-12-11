import AltuneShared
import Foundation

actor TelemetrySession {
    private let clock: any WallClock
    private let entropy: any TelemetryEntropy
    private var id: String
    private var lastActivityMs: Int

    init(clock: any WallClock, entropy: any TelemetryEntropy) {
        self.clock = clock
        self.entropy = entropy
        let now = Self.ms(clock.now())
        id = SessionRules.makeID(nowMs: now, random: entropy.random())
        lastActivityMs = now
    }

    func current() -> String {
        let now = Self.ms(clock.now())
        if SessionRules.rotates(lastActivityMs: lastActivityMs, nowMs: now) { start(at: now) }
        lastActivityMs = now
        return id
    }

    func restart() {
        start(at: Self.ms(clock.now()))
    }

    private func start(at now: Int) {
        id = SessionRules.makeID(nowMs: now, random: entropy.random())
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

    public init(
        clock: any WallClock,
        entropy: any TelemetryEntropy,
        sender: any EventSender,
        store: any OutboxStore,
        log: any TelemetryLog,
        appVersion: String
    ) {
        let session = TelemetrySession(clock: clock, entropy: entropy)
        let outbox = Outbox(
            clock: clock, entropy: entropy, sender: sender, store: store, log: log)
        self.session = session
        self.outbox = outbox
        errors = ClientErrorReporter(clock: clock, appVersion: appVersion) { event in
            await outbox.enqueue(event.withSession(await session.current()))
        }
    }

    public func record(_ event: ClientEvent) async {
        await outbox.enqueue(event.withSession(await session.current()))
    }

    public func recordScreenView(_ screen: Screen) async {
        guard let event = ClientEvent.screenView(screen) else { return }
        await record(event)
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
