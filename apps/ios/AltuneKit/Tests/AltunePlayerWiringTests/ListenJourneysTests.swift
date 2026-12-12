import AltuneLibrary
import AltunePlayback
import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Foundation
import Testing

private final class SteppedClock: MonotonicClock, @unchecked Sendable {
    var now = 1_000

    func nowMs() -> Int { now }
}

private final class Counter: @unchecked Sendable {
    private var count = 0

    func next() -> String {
        count += 1
        return "journey-\(count)"
    }
}

@MainActor
private final class Rig {
    let clock = SteppedClock()
    var events: [ClientEvent] = []
    var online = true
    private let counter = Counter()

    var types: [EventType] { events.map(\.type) }

    func make() -> ListenJourneys {
        let counter = counter
        return ListenJourneys(
            ListenJourneyDeps(
                journeys: JourneyEnv(clock: clock, newCorrelationID: { counter.next() }),
                record: { [self] event in events.append(event) },
                isOnline: { [self] in online },
                clock: clock))
    }

    func snapshot(_ id: String?, _ phase: PlayerPhase) -> PlayerSnapshot {
        var value = PlayerSnapshot.idle
        value.current = id.map {
            QueueTrack(LibraryEntry(id: $0, title: "Song", artist: "Artist", durationSeconds: 200))
        }
        value.phase = phase
        return value
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct ListenJourneysTests {
    @Test(
        "a request sends play_requested and the first sound sends audio_audible under the same id")
    func requestThenAudible() {
        let rig = Rig()
        let journeys = rig.make()
        journeys.observe(rig.snapshot("a", .loading))
        rig.clock.now += 400
        journeys.observe(rig.snapshot("a", .playing))
        journeys.observe(rig.snapshot("a", .playing))
        #expect(rig.types == [.playRequested, .audioAudible])
        #expect(rig.events[1].correlationID == rig.events[0].correlationID)
        #expect(rig.events[1].payload?["elapsed_ms"] == .int(400))
        #expect(rig.events[0].payload?["online"] == .bool(true))
    }

    @Test("starting another track ends track_left as not completed under the audible id")
    func leaveForAnotherTrack() {
        let rig = Rig()
        let journeys = rig.make()
        journeys.observe(rig.snapshot("a", .loading))
        journeys.observe(rig.snapshot("a", .playing))
        rig.clock.now += 5_000
        journeys.observe(rig.snapshot("b", .loading))
        #expect(rig.types == [.playRequested, .audioAudible, .trackLeft, .playRequested])
        let left = rig.events[2]
        #expect(left.correlationID == rig.events[1].correlationID)
        #expect(left.payload?["completed"] == .bool(false))
        #expect(left.payload?["no_error"] == .bool(true))
        #expect(left.payload?["elapsed_ms"] == .int(5_000))
    }

    @Test(
        "a track that ends starts the journey of the next one, which audio_audible then continues")
    func endedThenNext() {
        let rig = Rig()
        let journeys = rig.make()
        journeys.observe(rig.snapshot("a", .loading))
        journeys.observe(rig.snapshot("a", .playing))
        journeys.observe(rig.snapshot("a", .ended))
        journeys.observe(rig.snapshot("a", .ended))
        journeys.observe(rig.snapshot("b", .loading))
        journeys.observe(rig.snapshot("b", .playing))
        #expect(
            rig.types == [.playRequested, .audioAudible, .trackLeft, .trackEnded, .audioAudible])
        #expect(rig.events[2].payload?["completed"] == .bool(true))
        #expect(rig.events[4].correlationID == rig.events[3].correlationID)
    }

    @Test("time spent loading while listening is counted as a network stall in track_left")
    func stall() {
        let rig = Rig()
        let journeys = rig.make()
        journeys.observe(rig.snapshot("a", .loading))
        journeys.observe(rig.snapshot("a", .playing))
        journeys.observe(rig.snapshot("a", .loading))
        rig.clock.now += 700
        journeys.observe(rig.snapshot("a", .playing))
        journeys.observe(rig.snapshot("b", .loading))
        let left = rig.events.first { $0.type == .trackLeft }
        #expect(left?.payload?["stall_ms"] == .int(700))
        #expect(left?.payload?["stall_cause"] == .string("network"))
    }

    @Test("a track that fails for good ends track_left as an error")
    func failure() {
        let rig = Rig()
        let journeys = rig.make()
        journeys.observe(rig.snapshot("a", .loading))
        journeys.observe(rig.snapshot("a", .playing))
        journeys.observe(rig.snapshot("a", .failed))
        let left = rig.events.first { $0.type == .trackLeft }
        #expect(left?.payload?["no_error"] == .bool(false))
        #expect(left?.payload?["completed"] == .bool(false))
    }

    @Test("a restored queue ends the app_opened journey as queue_restored with the steps measured")
    func restored() throws {
        let rig = Rig()
        let opened = ClientEvent.beginAppOpened(
            env: JourneyEnv(clock: rig.clock, newCorrelationID: { "opened-1" }))
        rig.clock.now += 900
        let event = try #require(
            ListenJourneys.queueRestored(
                QueueRestoreReport(
                    sameTrack: true, positionMs: 30_000, fetchSavedQueueMs: 120, loadTracksMs: 200),
                opened: opened.journey))
        #expect(event.type == .queueRestored)
        #expect(event.correlationID == "opened-1")
        #expect(event.payload?["elapsed_ms"] == .int(900))
        #expect(event.payload?["same_track"] == .bool(true))
        #expect(event.payload?["position_ms"] == .int(30_000))
        #expect(event.payload?["fetch_saved_queue_ms"] == .int(120))
        #expect(event.payload?["load_tracks_ms"] == .int(200))
    }

    @Test(
        "a request that never made a sound sends no audio_audible, and a restored queue sends no request"
    )
    func silentRequest() {
        let rig = Rig()
        let journeys = rig.make()
        journeys.observe(rig.snapshot("a", .paused))
        journeys.observe(rig.snapshot("a", .playing))
        #expect(rig.types.isEmpty)
        journeys.observe(rig.snapshot("b", .loading))
        journeys.observe(rig.snapshot("b", .failed))
        journeys.observe(rig.snapshot("b", .loading))
        journeys.observe(rig.snapshot("b", .playing))
        #expect(rig.types == [.playRequested, .playRequested, .audioAudible])
    }
}
