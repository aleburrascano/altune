import AltuneAuthTesting
import AltunePlayerWiring
import AltuneTelemetry
import AltuneTelemetryTesting
import AltuneTestSupport
import Foundation
import Testing

/// A store whose first read waits for the test, as a slow disk would.
private actor SlowFirstLoadStore: OutboxStore {
    private let inner = InMemoryOutboxStore()
    private let gate = Gate()
    private var loads = 0

    func open() async {
        await gate.open()
    }

    func load() async throws(OutboxStoreError) -> [OutboxEntry] {
        loads += 1
        if loads == 1 { await gate.pass() }
        return try await inner.load()
    }

    func save(_ entries: [OutboxEntry]) async throws(OutboxStoreError) {
        try await inner.save(entries)
    }

    var saved: [OutboxEntry] { get async { await inner.entries } }
}

@Suite(.timeLimit(.minutes(1)))
struct TelemetryRecorderTests {
    @Test("events reach the outbox in the order they were recorded, even when the first is slow")
    func keepsOrder() async throws {
        let sender = FakeEventSender()
        let store = SlowFirstLoadStore()
        let telemetry = Telemetry(
            clock: ManualWallClock(start: Date(timeIntervalSince1970: 1_800_000_000)),
            entropy: SequentialEntropy(), sender: sender, store: store, log: RecordingLog(),
            appVersion: "1.2.3")
        let recorder = TelemetryRecorder(telemetry)

        for route in ["/a", "/b", "/c"] { recorder.screenView(route: route) }
        for _ in 0..<200 { await Task.yield() }
        await store.open()
        while await store.saved.count < 3 { await Task.yield() }
        await telemetry.flush()
        try await sender.log.waitForCalls(3)

        let routes = await sender.log.calls.map { event -> String? in
            guard case .string(let route)? = event.payload?["route"] else { return nil }
            return route
        }
        #expect(routes == ["/a", "/b", "/c"])
    }
}
