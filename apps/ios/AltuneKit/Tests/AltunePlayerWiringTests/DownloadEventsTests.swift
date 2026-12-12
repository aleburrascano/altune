import AltuneDownload
import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Foundation
import Testing

private final class SteppedClock: MonotonicClock, @unchecked Sendable {
    var now = 1_000

    func nowMs() -> Int { now }
}

@Suite(.timeLimit(.minutes(1)))
struct DownloadEventsTests {
    private let clock = SteppedClock()

    private var env: JourneyEnv {
        JourneyEnv(clock: clock, newCorrelationID: { "journey-1" })
    }

    @Test("a ready track ends its save as playable with the server's stage times")
    func playable() throws {
        let started = ClientEvent.beginTrackSaveRequested(env: env)
        clock.now += 4_000
        let status = ServerStatus(
            trackID: "t1", status: .ready,
            stages: AcquisitionStages(queueWaitMs: 5, searchMs: 7, downloadMs: 900))

        let ended = try #require(DownloadEvents.playable(started.journey, status: status))

        #expect(started.event.type == .trackSaveRequested)
        #expect(ended.type == .trackPlayable)
        #expect(ended.correlationID == "journey-1")
        #expect(ended.payload?["queue_wait_ms"] == .int(5))
        #expect(ended.payload?["download_ms"] == .int(900))
        #expect(ended.payload?["elapsed_ms"] == .int(4_000))
    }

    @Test("a track still pending or failed is not playable, and a journey ends once")
    func notPlayable() throws {
        let started = ClientEvent.beginTrackSaveRequested(env: env)

        #expect(
            DownloadEvents.playable(
                started.journey, status: ServerStatus(trackID: "t1", status: .failed))
                == nil)
        #expect(
            DownloadEvents.finished(
                started.journey, status: ServerStatus(trackID: "t1", status: .pending))
                == nil)

        let failed = try #require(
            DownloadEvents.finished(
                started.journey, status: ServerStatus(trackID: "t1", status: .failed)))
        #expect(failed.type == .acquireFinished)
        #expect(failed.payload?["playable"] == .bool(false))
        #expect(failed.payload?["failed"] == .bool(true))
        #expect(
            DownloadEvents.finished(
                started.journey, status: ServerStatus(trackID: "t1", status: .failed))
                == nil)
    }

    @Test("[acquisition.track.retry] a retry that ends ready reports playable")
    func retryFinished() throws {
        let started = ClientEvent.beginRetryTapped(env: env)

        let ended = try #require(
            DownloadEvents.finished(
                started.journey, status: ServerStatus(trackID: "t1", status: .ready)))

        #expect(started.event.type == .retryTapped)
        #expect(ended.payload?["playable"] == .bool(true))
    }
}
