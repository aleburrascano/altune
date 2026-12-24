import AltuneDownload
import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Testing

private struct FrozenClock: MonotonicClock {
    func nowMs() -> Int { 1_000 }
}

@MainActor
private final class Sent {
    var events: [ClientEvent] = []
}

@MainActor
@Suite("The journey of a save or a retry ends with the download", .timeLimit(.minutes(1)))
struct AcquisitionJourneysTests {
    private let song = TrackID("t1")
    private let noMatch = EndReport.failed(
        .noMatchFound, AcquisitionStages(queueWaitMilliseconds: 5))
    private let ready = EndReport.ready(
        AcquisitionStages(queueWaitMilliseconds: 5, downloadMilliseconds: 900))
    private let sent: Sent
    private let recorder: TelemetryRecorder
    private let acquisitions: AcquisitionJourneys

    init() {
        let sent = Sent()
        self.sent = sent
        recorder = TelemetryRecorder(
            journeys: JourneyEnv(clock: FrozenClock(), newCorrelationID: { "j" }),
            send: { event in MainActor.assumeIsolated { sent.events.append(event) } })
        acquisitions = AcquisitionJourneys(recorder: recorder)
    }

    private var types: [EventType] { sent.events.map(\.type) }

    private func retry() {
        acquisitions.retried(song, recorder.begin { ClientEvent.beginRetryTapped(env: $0) })
    }

    @Test("a failed end says why, and how long the song waited")
    func reason() {
        retry()

        acquisitions.ending(song)(.ended(noMatch))

        #expect(types == [.retryTapped, .acquireFinished])
        #expect(sent.events.last?.payload?["failure_reason"] == .string("no_source"))
        #expect(sent.events.last?.payload?["queue_wait_ms"] == .int(5))
    }

    @Test("a change that the list drops reports nothing, and a shown one reports both events")
    func droppedChange() {
        _ = acquisitions.stateChanged(.sse)
        #expect(types.isEmpty)

        acquisitions.stateChanged(.poll)(true)
        #expect(types == [.serverStateChanged, .statusShown])
        #expect(sent.events.last?.payload?["shown_matches_server"] == .bool(true))
    }

    @Test("a retry that is tapped before the old end is known does not end with it")
    func retryBeforeOldEnd() {
        let oldEnd = acquisitions.ending(song)
        retry()

        oldEnd(.ended(noMatch))
        #expect(types == [.retryTapped])

        acquisitions.ending(song)(.ended(ready))
        #expect(types == [.retryTapped, .acquireFinished])
        #expect(sent.events.last?.payload?["playable"] == .bool(true))
    }

    @Test("a song that still runs keeps its retry for the next end")
    func stillRunning() {
        retry()

        acquisitions.ending(song)(.stillRunning)
        #expect(types == [.retryTapped])

        acquisitions.ending(song)(.ended(ready))
        #expect(types == [.retryTapped, .acquireFinished])
    }

    @Test("a save that fails becomes playable once its retry succeeds")
    func playableAfterRetry() {
        let save = recorder.begin { ClientEvent.beginTrackSaveRequested(env: $0) }
        func companion() -> Journey<TrackSaveRequestedStart> {
            recorder.companion(of: save) { ClientEvent.beginTrackSaveRequested(env: $0) }
        }
        acquisitions.saveRequested(song, playable: save, finished: companion(), bar: companion())
        acquisitions.ending(song)(.ended(noMatch))
        #expect(types == [.trackSaveRequested, .acquireFinished])

        retry()
        acquisitions.ending(song)(.ended(ready))

        #expect(types.suffix(3) == [.retryTapped, .trackPlayable, .acquireFinished])
        #expect(sent.events.count == 5)
        #expect(sent.events[3].payload?["queue_wait_ms"] == .int(5))
        #expect(sent.events[3].payload?["download_ms"] == .int(900))
    }
}
