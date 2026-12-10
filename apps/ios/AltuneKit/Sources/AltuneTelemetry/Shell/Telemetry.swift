import AltuneShared
import Foundation

/// The session an event belongs to: new at launch, after sign-out, and after half an hour
/// without an event.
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

/// What the app reports to the server, and how it survives a slow or lost connection.
///
/// Every call returns quickly and never throws: a failed send is logged and queued. The app calls
/// `flush()` when the scene goes to the background (and when it comes back), `setOwner` once the
/// signed-in user is known and `signOut()` when they leave.
public final class Telemetry: Sendable {
    private let session: TelemetrySession
    private let outbox: Outbox
    private let errors: ClientErrorReporter

    /// - Parameter appVersion: the bundle version, read by the app and passed in.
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

    /// `route` is the screen's pattern (`/track/:provider/:externalId`), never an address with ids
    /// or the search text.
    public func recordScreenView(route: String) async {
        await record(.screenView(route: route))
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

    /// Ties what is waiting and what comes next to this user. Other users' events are kept
    /// unsent until they sign in, and dropped when this user is known.
    public func setOwner(_ userID: String?) async {
        await outbox.setOwner(userID)
    }

    /// Clears everything waiting and starts a new session.
    public func signOut() async {
        await outbox.clear()
        await session.restart()
    }

    /// Sends what is waiting. Call it when the scene phase changes to the background.
    public func flush() async {
        await outbox.flush()
    }

    /// Stops the timers. Nothing is sent after this.
    public func dispose() async {
        await errors.dispose()
        await outbox.dispose()
    }
}
