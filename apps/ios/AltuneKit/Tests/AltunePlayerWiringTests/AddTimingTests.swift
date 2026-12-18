import AltunePlayerWiring
import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTelemetry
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

private final class SteppedClock: MonotonicClock, @unchecked Sendable {
    private let lock = NSLock()
    private var now = 5_000

    func nowMs() -> Int {
        lock.withLock { now }
    }

    func advance(by milliseconds: Int) {
        lock.withLock { now += milliseconds }
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct AddTimingTests {
    private let sent = Collected()
    private let clock = SteppedClock()
    private let recorder: TelemetryRecorder
    private let events: SearchEvents

    init() {
        let sent = sent
        recorder = TelemetryRecorder(
            journeys: JourneyEnv(clock: clock, newCorrelationID: { UUID().uuidString }),
            send: { sent.add($0) })
        events = SearchEvents(
            recorder: recorder, acquisitions: AcquisitionJourneys(recorder: recorder))
    }

    private func tap(_ key: SaveKey) {
        events.added(key: key, journey: recorder.begin { ClientEvent.beginAddTapped(env: $0) })
    }

    private func rowShown() -> ClientEvent? {
        sent.events.first { $0.type == .rowShowsAdded }
    }

    @Test("[discover.result.add] the tap-to-busy-row time is sent, not the server wait")
    func tapToState() {
        tap("k")
        clock.advance(by: 40)
        events.signals.rowShowsBusy("k")
        clock.advance(by: 500)
        events.signals.trackCreated("k", "t1")
        events.signals.rowShowsAdded("k")

        #expect(rowShown()?.payload?["tap_to_state_ms"] == .int(40))
        #expect(rowShown()?.payload?["elapsed_ms"] == .int(540))
    }

    @Test("[discover.result.add] a tap that never reaches the busy row sends no tap_to_state_ms")
    func noBusyState() {
        tap("k")
        clock.advance(by: 300)
        events.signals.trackCreated("k", "t1")
        events.signals.rowShowsAdded("k")

        #expect(rowShown() != nil)
        #expect(rowShown()?.payload?["tap_to_state_ms"] == nil)
    }

    @Test("a busy row nobody tapped to add sends nothing")
    func busyWithoutTap() {
        events.signals.rowShowsBusy("k")

        #expect(sent.events.isEmpty)
    }

    @Test("the server answer arriving later does not move the time measured at busy")
    func answerAfterBusy() {
        tap("k")
        clock.advance(by: 25)
        events.signals.rowShowsBusy("k")
        clock.advance(by: 100)
        events.signals.trackCreated("k", "t1")
        events.signals.rowShowsAdded("k")

        #expect(rowShown()?.payload?["tap_to_state_ms"] == .int(25))
    }
}
