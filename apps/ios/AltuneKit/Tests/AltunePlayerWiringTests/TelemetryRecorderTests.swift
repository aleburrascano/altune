import AltuneAuthTesting
import AltunePlayback
import AltunePlayerWiring
import AltuneTelemetry
import AltuneTelemetryTesting
import AltuneTestSupport
import Foundation
import Testing

private final class Collected: @unchecked Sendable {
    private let lock = NSLock()
    private var stored: [ClientEvent] = []

    var events: [ClientEvent] {
        lock.withLock { stored }
    }

    func add(_ event: ClientEvent) {
        lock.withLock { stored.append(event) }
    }
}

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
    @Test("every screen is enqueued, signed in or not")
    func screensRecord() {
        let seen = Collected()
        let recorder = TelemetryRecorder { event in seen.add(event) }

        for screen in Screen.allCases { recorder.screenView(screen) }

        let recorded = seen.events.compactMap { event -> String? in
            guard case .string(let name)? = event.payload?["screen"] else { return nil }
            return name
        }
        #expect(recorded == Screen.allCases.map(\.rawValue))
    }

    @Test("an action is recorded as action_performed with its name")
    func actionPerformed() {
        let seen = Collected()
        let recorder = TelemetryRecorder(
            actionEvent: { ClientEvent.buildActionPerformed(action: $0) },
            send: { event in seen.add(event) })

        recorder.perform(.appShellTabSelect)

        let events = seen.events
        #expect(events.map(\.type) == [.actionPerformed])
        #expect(events.first?.payload == ["action": .string("app-shell.tab.select")])
    }

    @Test("an action sends nothing until its event is wired")
    func actionWaitsForItsEvent() {
        let seen = Collected()
        let recorder = TelemetryRecorder { event in seen.add(event) }

        recorder.perform(.appShellTabSelect)

        #expect(seen.events.isEmpty)
    }

    @Test("a journey an action begins sends its start and ends once with the same id")
    func journeyFromAction() {
        let seen = Collected()
        let recorder = TelemetryRecorder { event in seen.add(event) }

        let journey = recorder.begin { ClientEvent.beginSigninSubmitted(env: $0) }
        recorder.record(ClientEvent.endSessionEstablished(journey: journey))
        recorder.record(ClientEvent.endSessionEstablished(journey: journey))

        let events = seen.events
        #expect(events.map(\.type) == [.signinSubmitted, .sessionEstablished])
        #expect(events[0].correlationID == journey.correlationID)
        #expect(events[1].correlationID == journey.correlationID)
        #expect(events[1].payload?["elapsed_ms"] != nil)
    }

    @Test("a flush waits for every event recorded before it and sends them")
    func flushSendsWhatWasRecorded() async {
        let sender = FakeEventSender()
        let clock = ManualWallClock(start: Date(timeIntervalSince1970: 1_800_000_000))
        let telemetry = Telemetry(
            clock: clock, monotonic: clock,
            entropy: SequentialEntropy(), sender: sender, store: InMemoryOutboxStore(),
            log: RecordingLog(), appVersion: "1.2.3", persistWindowMs: 0)
        await telemetry.setOwner("user-1")
        let recorder = TelemetryRecorder(telemetry)

        recorder.screenView(.search)
        recorder.screenView(.library)
        await recorder.flush()

        #expect(await sender.log.calls.count == 2)
    }

    @Test("an owner adopted through the recorder is in place before the event recorded after it")
    func ownerBeforeTheEventAfterIt() async {
        let sender = FakeEventSender()
        let clock = ManualWallClock(start: Date(timeIntervalSince1970: 1_800_000_000))
        let telemetry = Telemetry(
            clock: clock, monotonic: clock,
            entropy: SequentialEntropy(), sender: sender, store: InMemoryOutboxStore(),
            log: RecordingLog(), appVersion: "1.2.3", persistWindowMs: 0)
        let recorder = TelemetryRecorder(telemetry)

        recorder.setOwner("user-1")
        recorder.screenView(.search)
        await recorder.flush()

        #expect(await sender.log.calls.count == 1)
    }

    @Test("a restored queue adopts its owner first, so queue_restored is stamped with it")
    @MainActor
    func restoredQueueKeepsItsOwner() async {
        let report = QueueRestoreReport(
            sameTrack: true, positionMs: 1_000, fetchSavedQueueMs: 10, loadTracksMs: 20)
        let sender = FakeEventSender()
        await sender.onSend { _ in .failure(.network) }
        let store = InMemoryOutboxStore()
        let clock = ManualWallClock(start: Date(timeIntervalSince1970: 1_800_000_000))
        let telemetry = Telemetry(
            clock: clock, monotonic: clock,
            entropy: SequentialEntropy(), sender: sender, store: store,
            log: RecordingLog(), appVersion: "1.2.3", persistWindowMs: 0)
        let recorder = TelemetryRecorder(telemetry)
        let opened = ClientEvent.beginAppOpened(env: telemetry.journeys).journey

        ListenJourneys.recordQueueRestored(
            report, opened: opened, owner: "user-1", on: recorder)
        await recorder.flush()

        let queued = await store.entries.filter { $0.event.type == .queueRestored }
        #expect(queued.map(\.owner) == ["user-1"])
    }

    @Test("events reach the outbox in the order they were recorded, even when the first is slow")
    func keepsOrder() async throws {
        let sender = FakeEventSender()
        let store = SlowFirstLoadStore()
        let clock = ManualWallClock(start: Date(timeIntervalSince1970: 1_800_000_000))
        let telemetry = Telemetry(
            clock: clock, monotonic: clock,
            entropy: SequentialEntropy(), sender: sender, store: store, log: RecordingLog(),
            appVersion: "1.2.3", persistWindowMs: 0)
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
