import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Foundation
import Testing

private struct FrozenClock: MonotonicClock {
    func nowMs() -> Int { 1_000 }
}

@Suite(.timeLimit(.minutes(1)))
struct OfflineEventsTests {
    private var env: JourneyEnv {
        JourneyEnv(clock: FrozenClock(), newCorrelationID: { "j1" })
    }

    @Test("[offline-saves.save] one song, up to 50 and over 50 are told apart on the request")
    func saveSizes() {
        #expect(OfflineEvents.saveSize(forCount: 0) == .song)
        #expect(OfflineEvents.saveSize(forCount: 1) == .song)
        #expect(OfflineEvents.saveSize(forCount: 2) == .playlistUpTo50)
        #expect(OfflineEvents.saveSize(forCount: 50) == .playlistUpTo50)
        #expect(OfflineEvents.saveSize(forCount: 51) == .playlistOver50)

        let started = ClientEvent.beginSaveRequested(
            env: env, saveSize: OfflineEvents.saveSize(forCount: 60))
        #expect(started.event.type == .saveRequested)
        #expect(started.event.payload?["save_size"] == .string("playlist_over_50"))
    }

    @Test("[offline-downloads.track.remove] a removal reports what went and what stayed, once")
    func removeFinished() throws {
        let started = ClientEvent.beginRemoveRequested(env: env)

        let ended = try #require(
            OfflineEvents.removeFinished(started.journey, requested: 5, failed: 2))

        #expect(started.event.type == .removeRequested)
        #expect(ended.type == .removeFinished)
        #expect(ended.payload?["requested"] == .int(5))
        #expect(ended.payload?["removed"] == .int(3))
        #expect(ended.payload?["left_behind"] == .int(2))
        #expect(OfflineEvents.removeFinished(started.journey, requested: 5, failed: 2) == nil)
    }
}
