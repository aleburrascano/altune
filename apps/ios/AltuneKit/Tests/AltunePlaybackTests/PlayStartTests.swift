import AltunePlayback
import AltunePlaybackTesting
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct PlayStartTests {
    private func payloads(_ rig: Rig) async -> [PlayStartPayload] {
        await rig.sink.log.calls
    }

    @Test("a play start reports the time to sound, its steps and how long the sound took to move")
    func fullReport() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.time.advance(byMs: 50)
        rig.engine.emit(.state(.ready))
        rig.time.advance(byMs: 70)
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.time(positionMs: 1_000))
        rig.time.advance(byMs: 300)
        rig.engine.emit(.time(positionMs: 1_600))

        try await rig.sink.log.waitForCalls(1)
        let payload = try #require(await payloads(rig).first)
        #expect(payload["outcome"] == .text("playing"))
        #expect(payload["trigger"] == .text("play"))
        #expect(payload["cold"] == .flag(true))
        #expect(payload["start_ms"] == .number(120))
        #expect(payload["urls_ms"] == .number(0))
        #expect(payload["ready_ms"] == .number(50))
        #expect(payload["progress_ms"] == .number(300))
        #expect(payload["prefetched"] == .flag(false))
        #expect(payload["url_prefetched"] == .flag(false))
        #expect(payload["cache_hit"] == .flag(false))
        #expect(payload["first_play_since_launch"] == .flag(true))
        #expect(payload["since_launch_ms"] == .number(0))
        #expect(payload["session_restoring"] == .flag(false))
        #expect(payload["route"] == .text("unknown"))
    }

    @Test("a start that makes no progress reports without it after five seconds")
    func noProgress() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.time.advance(byMs: 5_000)

        try await rig.sink.log.waitForCalls(1)
        let payload = try #require(await payloads(rig).first)
        #expect(payload["outcome"] == .text("playing"))
        #expect(payload["progress_ms"] == nil)
    }

    @Test("a start that never makes a sound reports never_started after a minute")
    func neverStarted() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.time.advance(byMs: 60_000)

        try await rig.sink.log.waitForCalls(1)
        let payload = try #require(await payloads(rig).first)
        #expect(payload["outcome"] == .text("never_started"))
        #expect(payload["trigger"] == .text("play"))
        #expect(payload["progress_ms"] == nil)
    }

    @Test("a start that is paused before it makes a sound is not reported")
    func pausedFirst() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"])
        player.pause()
        rig.time.advance(byMs: 60_000)

        player.skipNext()
        await eventually { rig.engine.loads.count == 2 }
        rig.engine.emit(.state(.playing))
        rig.time.advance(byMs: 5_000)

        try await rig.sink.log.waitForCalls(1)
        let sent = await payloads(rig)
        #expect(sent.count == 1)
        #expect(sent.first?["trigger"] == .text("queue"))
    }

    @Test("a second start is warm, not the first since launch, and knows its url was ready")
    func secondStart() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"])
        rig.engine.emit(.state(.playing))
        try await rig.urls.log.waitForCalls(2)
        for _ in 0..<50 { await Task.yield() }

        player.skipNext()
        await eventually { rig.engine.loads.count == 2 }
        rig.engine.emit(.state(.playing))
        rig.time.advance(byMs: 5_000)

        try await rig.sink.log.waitForCalls(2)
        let second = try #require(await payloads(rig).last)
        #expect(second["trigger"] == .text("queue"))
        #expect(second["cold"] == .flag(false))
        #expect(second["first_play_since_launch"] == .flag(false))
        #expect(second["url_prefetched"] == .flag(true))
    }

    @Test("the trigger says a remote control started it")
    func remoteTrigger() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"])
        player.handle(.next)
        await eventually { rig.engine.loads.count == 2 }
        rig.engine.emit(.state(.playing))
        rig.time.advance(byMs: 5_000)

        try await rig.sink.log.waitForCalls(1)
        #expect(await payloads(rig).first?["trigger"] == .text("remote"))
    }

    @Test("a start made while sign-in is renewing says so")
    func renewing() async throws {
        let rig = Rig(renewing: true)
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.time.advance(byMs: 60_000)
        try await rig.sink.log.waitForCalls(1)
        #expect(await payloads(rig).first?["session_restoring"] == .flag(true))
    }

    @Test("the time since launch is measured from the launch moment on the monotonic clock")
    func sinceLaunch() async throws {
        let rig = Rig()
        rig.time.advance(byMs: 4_000)
        let feature = PlaybackFeature(
            servers: rig.servers, wallClock: rig.wall, clock: rig.time, timers: rig.time,
            probes: PlayProbes(launchedAtMs: 1_000, isSessionRenewing: { false }), newSeed: { 1 })
        let player = feature.makePlayer(engine: rig.engine)
        await rig.play(player, ["a"])
        rig.time.advance(byMs: 60_000)

        try await rig.sink.log.waitForCalls(1)
        #expect(await payloads(rig).first?["since_launch_ms"] == .number(3_000))
    }

    @Test("sign-out drops a start still being timed")
    func resetDrops() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        player.reset()
        rig.time.advance(byMs: 60_000)
        for _ in 0..<50 { await Task.yield() }
        #expect(await payloads(rig).isEmpty)
    }
}
