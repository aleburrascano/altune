import AltuneAuthTesting
import AltunePlayerWiring
import AltuneTelemetry
import AltuneTelemetryTesting
import AltuneTestSupport
import Foundation
import Synchronization
import Testing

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
    @Test("a screen shown with no session is never enqueued, and a signed-in screen is")
    func screensRecordOnlyWithASession() {
        let seen = Mutex<[ClientEvent]>([])
        let recorder = TelemetryRecorder { event in seen.withLock { $0.append(event) } }

        for screen in Screen.allCases { recorder.screenView(screen) }

        let recorded = seen.withLock { $0 }.compactMap { event -> String? in
            guard case .string(let name)? = event.payload?["screen"] else { return nil }
            return name
        }
        #expect(recorded == Screen.allCases.filter(\.isSignedIn).map(\.rawValue))
        #expect(Screen.allCases.contains { !$0.isSignedIn })
        #expect(!recorded.contains("sign_in"))
    }

    @Test("events reach the outbox in the order they were recorded, even when the first is slow")
    func keepsOrder() async throws {
        let sender = FakeEventSender()
        let store = SlowFirstLoadStore()
        let telemetry = Telemetry(
            clock: ManualWallClock(start: Date(timeIntervalSince1970: 1_800_000_000)),
            entropy: SequentialEntropy(), sender: sender, store: store, log: RecordingLog(),
            appVersion: "1.2.3")
        let recorder = TelemetryRecorder(telemetry)

        for screen in [Screen.search, .library, .settings] { recorder.screenView(screen) }
        for _ in 0..<200 { await Task.yield() }
        await store.open()
        while await store.saved.count < 3 { await Task.yield() }

        let routes = await store.saved.map { entry -> String? in
            guard case .string(let route)? = entry.event.payload?["route"] else { return nil }
            return route
        }
        #expect(routes == ["/search", "/library", "/settings"])
    }
}
