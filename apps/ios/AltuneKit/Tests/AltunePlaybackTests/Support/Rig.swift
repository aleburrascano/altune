import AltuneAuthTesting
import AltunePlayback
import AltunePlaybackTesting
import Foundation
import Testing

/// A whole player on fakes and two clocks the test moves by hand.
@MainActor
struct Rig {
    nonisolated static let start = Date(timeIntervalSince1970: 1_800_000_000)
    nonisolated static let urlLifetime: TimeInterval = 3_600

    let engine = FakePlayerEngine()
    let urls = FakeAudioURLServer(expiresAt: Rig.start.addingTimeInterval(Rig.urlLifetime))
    let queueState = FakeQueueStateServer()
    let lyrics = FakeLyricsServer()
    let recovery = FakeAudioRecoveryServer()
    let sink = RecordingPlayStartSink()
    let wall = ManualWallClock(start: Rig.start)
    let time = ManualTime()
    var renewing = false

    var servers: PlaybackServers {
        PlaybackServers(
            urls: urls, queueState: queueState, recovery: recovery, lyrics: lyrics,
            playStarts: sink)
    }

    func feature(seed: UInt32 = 42) -> PlaybackFeature {
        let renewing = renewing
        return PlaybackFeature(
            servers: servers, wallClock: wall, clock: time, timers: time,
            probes: PlayProbes(launchedAtMs: 0, isSessionRenewing: { renewing }),
            newSeed: { seed })
    }

    func player(seed: UInt32 = 42) -> PlayerController {
        feature(seed: seed).makePlayer(engine: engine)
    }

    /// Plays the tracks and waits until the first one is loaded into the engine.
    func play(
        _ player: PlayerController,
        _ ids: [String],
        from index: Int = 0
    ) async {
        let before = engine.loads.count
        player.playTracks(ids.map(Self.track), startIndex: index)
        await eventually("the engine never got the track") { engine.loads.count > before }
    }

    /// What the url server answers: every asked-for track, expiring `urlLifetime` after `start`.
    nonisolated static func batch(_ ids: [String], prefetch: Bool = true) -> AudioURLBatch {
        AudioURLBatch(
            urls: ids.map {
                FakeAudioURLServer.url(for: $0, expiresAt: start.addingTimeInterval(urlLifetime))
            },
            prefetchEnabled: prefetch)
    }

    nonisolated static func track(_ id: String) -> QueueTrack {
        .library(id: id, title: "Song \(id)", artist: "Artist", durationSeconds: 200)
    }
}

/// Lets the main actor run pending tasks until a condition holds. It is bounded, so a condition
/// that never comes fails the test instead of hanging it.
@MainActor
func eventually(
    _ message: Comment = "the condition never held",
    sourceLocation: SourceLocation = #_sourceLocation,
    _ condition: @MainActor () -> Bool
) async {
    for _ in 0..<5_000 {
        if condition() { return }
        await Task.yield()
    }
    Issue.record(message, sourceLocation: sourceLocation)
}
