import AltuneAuthTesting
import AltuneTelemetry
import AltuneTelemetryTesting
import Foundation

struct TelemetryRig {
    static let start = Date(timeIntervalSince1970: 1_800_000_000)

    let clock = ManualWallClock(start: TelemetryRig.start)
    let sender = FakeEventSender()
    let store: InMemoryOutboxStore
    let entropy = SequentialEntropy()
    let log = RecordingLog()
    let telemetry: Telemetry

    init(holding entries: [OutboxEntry] = [], persistWindowMs: Int = 0) {
        store = InMemoryOutboxStore(holding: entries)
        telemetry = Telemetry(
            clock: clock, monotonic: clock, entropy: entropy, sender: sender, store: store,
            log: log, appVersion: "1.2.3", persistWindowMs: persistWindowMs)
    }

    func record(_ count: Int = 1) async {
        for _ in 0..<count { await telemetry.record(ClientEvent.buildScreenView()) }
    }

    func sessionID(_ event: WireEvent) -> String? {
        guard case .string(let id)? = event.payload?["session_id"] else { return nil }
        return id
    }

    static func entry(_ id: String, owner: String?, open: Bool = false) -> OutboxEntry {
        OutboxEntry(
            event: WireEvent(
                type: .screenView, searchID: nil, correlationID: nil,
                payload: ["session_id": .string("old")], eventID: id,
                clientOccurredAt: "2026-12-10T08:00:00.000Z"),
            owner: owner, open: open)
    }
}
