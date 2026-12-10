import AltuneAuthTesting
import AltuneTelemetry
import AltuneTelemetryTesting
import Foundation

/// A `Telemetry` on a manual clock, a fake sender and an in-memory store.
struct TelemetryRig {
    static let start = Date(timeIntervalSince1970: 1_800_000_000)

    let clock = ManualWallClock(start: TelemetryRig.start)
    let sender = FakeEventSender()
    let store: InMemoryOutboxStore
    let entropy = SequentialEntropy()
    let log = RecordingLog()
    let telemetry: Telemetry

    init(holding entries: [OutboxEntry] = []) {
        store = InMemoryOutboxStore(holding: entries)
        telemetry = Telemetry(
            clock: clock, entropy: entropy, sender: sender, store: store, log: log,
            appVersion: "1.2.3")
    }

    func record(_ count: Int = 1, type: EventType = .screenView) async {
        for _ in 0..<count { await telemetry.record(ClientEvent(type: type)) }
    }

    func sessionID(_ event: WireEvent) -> String? {
        guard case .string(let id)? = event.payload?["session_id"] else { return nil }
        return id
    }

    /// An entry left by an earlier launch.
    static func entry(_ id: String, owner: String?) -> OutboxEntry {
        OutboxEntry(
            event: WireEvent(
                type: .screenView, searchID: nil, correlationID: nil,
                payload: ["session_id": .string("old")], eventID: id,
                clientOccurredAt: "2026-12-10T08:00:00.000Z"),
            owner: owner)
    }
}
