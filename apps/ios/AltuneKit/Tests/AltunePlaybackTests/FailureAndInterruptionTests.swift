import AltunePlayback
import AltunePlaybackTesting
import AltuneShared
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct FailureAndInterruptionTests {
    @Test("a failing source is tried once more with a fresh url, from where it stopped")
    func retriesOnce() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.engine.positionMs = 30_000

        rig.engine.emit(.failed(.network))
        await eventually { rig.engine.loads.count == 2 }
        try await rig.urls.log.waitForCalls(2)
        #expect(rig.engine.loads[1].startMs == 30_000)
        #expect(rig.engine.loads[1].autoplay)

        rig.engine.emit(.failed(.network))
        #expect(player.snapshot.phase == .failed)
        #expect(player.snapshot.failure == .request(.offline))
        try await rig.recovery.log.waitForCalls(1)
        #expect(await rig.recovery.log.calls == ["a"])
    }

    @Test("playing again earns the track another retry")
    func retryResets() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.failed(.unknown))
        await eventually { rig.engine.loads.count == 2 }
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.failed(.unknown))
        await eventually { rig.engine.loads.count == 3 }
        #expect(player.snapshot.phase != .failed)
    }

    @Test("audio that cannot be decoded shows at once, without a retry")
    func decode() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])

        rig.engine.emit(.failed(.decode))

        #expect(player.snapshot.phase == .failed)
        #expect(player.snapshot.failure == .unplayable)
        #expect(player.snapshot.failure?.message == "This track can't be played.")
        try await rig.recovery.log.waitForCalls(1)
        #expect(rig.engine.loads.count == 1)
    }

    @Test("a url the server would not give shows the reason and never reaches the engine")
    func noURL() async {
        let rig = Rig()
        await rig.urls.onResolve { _ in .failure(.offline) }
        let player = rig.player()
        player.playTracks([Rig.track("a")], startIndex: 0)
        await eventually { player.snapshot.phase == .failed }

        #expect(player.snapshot.failure == .request(.offline))
        #expect(player.snapshot.failure?.message.contains("offline") == true)
        #expect(rig.engine.loads.isEmpty)
    }

    @Test("a track with neither an id nor a preview cannot be played")
    func unplayable() async {
        let rig = Rig()
        let player = rig.player()
        let bare = QueueTrack(key: "x", trackID: nil, title: "X", artist: "Y")
        player.playTracks([bare], startIndex: 0)
        await eventually { player.snapshot.phase == .failed }
        #expect(player.snapshot.failure == .unplayable)
    }

    @Test("retry loads the failed track again from where it was")
    func retryButton() async {
        let rig = Rig()
        await rig.urls.onResolve { _ in .failure(.timedOut) }
        let player = rig.player()
        player.playTracks([Rig.track("a")], startIndex: 0)
        await eventually { player.snapshot.phase == .failed }

        await rig.urls.onResolve { ids in .success(Rig.batch(ids)) }
        player.retry()
        await eventually { rig.engine.loads.count == 1 }
        #expect(player.snapshot.failure == nil)
    }

    @Test("the recovery budget allows two quick attempts, then makes the track wait")
    func recoveryBudget() async {
        let rig = Rig()
        let recovery = AudioRecovery(server: rig.recovery, clock: rig.time)
        #expect(await recovery.recover(trackID: "a") == .requested)
        #expect(await recovery.recover(trackID: "a") == .requested)
        #expect(await recovery.recover(trackID: "a") == .skipped)
        rig.time.advance(byMs: 30_001)
        #expect(await recovery.recover(trackID: "a") == .requested)
        #expect(await rig.recovery.log.calls == ["a", "a", "a"])

        recovery.reset()
        #expect(await recovery.recover(trackID: "a") == .requested)
    }

    @Test("a refused recovery request says why")
    func recoveryFailure() async {
        let rig = Rig()
        await rig.recovery.onRecover { _ in .failure(.refused(.notFound)) }
        let recovery = AudioRecovery(server: rig.recovery, clock: rig.time)
        #expect(await recovery.recover(trackID: "a") == .failed(.refused(.notFound)))
    }

    @Test("another app taking the audio pauses, and giving it back resumes what was playing")
    func interruption() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))

        rig.engine.emit(.interruption(.began))
        #expect(player.snapshot.phase == .paused)
        #expect(rig.engine.count(of: .pause) == 1)

        rig.engine.emit(.interruption(.ended(shouldResume: true)))
        #expect(rig.engine.count(of: .play) == 1)
        #expect(player.snapshot.phase == .loading)
    }

    @Test("an interruption that says not to resume leaves the track paused")
    func interruptionNoResume() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.interruption(.began))
        rig.engine.emit(.interruption(.ended(shouldResume: false)))
        #expect(rig.engine.count(of: .play) == 0)
        #expect(player.snapshot.phase == .paused)
    }

    @Test("an interruption over a paused track never starts it")
    func interruptionWhilePaused() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        player.pause()
        rig.engine.emit(.interruption(.began))
        rig.engine.emit(.interruption(.ended(shouldResume: true)))
        #expect(rig.engine.count(of: .play) == 0)
    }

    @Test("pressing play during an interruption is not undone, or repeated, when it ends")
    func personChoosesDuringInterruption() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.interruption(.began))
        player.resume()
        rig.engine.emit(.interruption(.ended(shouldResume: true)))
        #expect(rig.engine.count(of: .play) == 1)
    }

    @Test("headphones pulled out pause, and nothing resumes them")
    func routeChange() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))

        rig.engine.emit(.routeChange(.other))
        #expect(player.snapshot.phase == .playing)
        rig.engine.emit(.routeChange(.outputRemoved))
        #expect(player.snapshot.phase == .paused)
        rig.engine.emit(.interruption(.ended(shouldResume: true)))
        #expect(rig.engine.count(of: .play) == 0)
    }

    @Test("a track whose url ran out is asked for again before it plays on")
    func expiredURL() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.wall.advance(by: Rig.urlLifetime - 60)

        player.seek(toMs: 10_000)

        await eventually { rig.engine.loads.count == 2 }
        try await rig.urls.log.waitForCalls(2)
        #expect(rig.engine.loads[1].startMs == 10_000)
        #expect(rig.engine.loads[1].autoplay)
    }
}
