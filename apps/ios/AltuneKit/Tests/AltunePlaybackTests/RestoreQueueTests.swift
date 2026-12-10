import AltunePlayback
import AltunePlaybackTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct RestoreQueueTests {
    private func settle() async {
        for _ in 0..<50 { await Task.yield() }
    }

    private func saved(currentTrack: QueueTrack?) -> SavedQueue {
        SavedQueue(
            trackIDs: ["a", "b", "c"], naturalOrder: ["a", "b", "c"], currentIndex: 1,
            positionMs: 12_000, shuffled: false, repeatMode: .all, currentTrack: currentTrack)
    }

    nonisolated private static func library(
        _ ids: [String]
    ) -> Result<LibraryTracks, RequestFailure> {
        .success(LibraryTracks(tracks: ids.map(Rig.track), truncated: false))
    }

    @Test("start shows the saved track paused where it stopped, then the whole queue")
    func restore() async {
        let rig = Rig()
        let saved = saved(currentTrack: Rig.track("b"))
        await rig.queueState.onLoad { .success(saved) }
        await rig.queueState.onLibraryTracks { Self.library(["a", "b", "c"]) }
        let player = rig.player()

        player.start()
        await eventually { rig.engine.loads.count == 1 }
        #expect(rig.engine.loads.first?.url.absoluteString == "https://audio.altune.test/b.m4a")
        #expect(rig.engine.loads.first?.startMs == 12_000)
        #expect(rig.engine.loads.first?.autoplay == false)

        await eventually { player.snapshot.queue.count == 3 }
        #expect(player.snapshot.current?.key == "b")
        #expect(player.snapshot.currentIndex == 1)
        #expect(player.snapshot.repeatMode == .all)
        #expect(player.snapshot.phase == .paused)
        #expect(player.snapshot.positionMs == 12_000)
        #expect(rig.engine.loads.count == 1)
    }

    @Test("without a saved current track the queue appears first, then its track loads paused")
    func restoreWithoutPlaceholder() async {
        let rig = Rig()
        let saved = saved(currentTrack: nil)
        await rig.queueState.onLoad { .success(saved) }
        await rig.queueState.onLibraryTracks { Self.library(["a", "b", "c"]) }
        let player = rig.player()

        player.start()
        await eventually { rig.engine.loads.count == 1 }

        #expect(rig.engine.loads.first?.startMs == 12_000)
        #expect(rig.engine.loads.first?.autoplay == false)
        #expect(player.snapshot.queue.map(\.key) == ["a", "b", "c"])
    }

    @Test("a saved track the library no longer has is dropped from the restored queue")
    func restoreDropsGone() async {
        let rig = Rig()
        let saved = saved(currentTrack: nil)
        await rig.queueState.onLoad { .success(saved) }
        await rig.queueState.onLibraryTracks { Self.library(["a", "c"]) }
        let player = rig.player()

        player.start()
        await eventually { player.snapshot.queue.count == 2 }

        #expect(player.snapshot.queue.map(\.key) == ["a", "c"])
        await eventually { rig.engine.loads.count == 1 }
        #expect(rig.engine.loads.first?.startMs == 0)
    }

    @Test("starting something else while the library loads makes the restore give up")
    func restoreYields() async throws {
        let rig = Rig()
        let gate = Gate()
        let saved = saved(currentTrack: nil)
        await rig.queueState.onLoad { .success(saved) }
        await rig.queueState.onLibraryTracks {
            await gate.pass()
            return Self.library(["a", "b", "c"])
        }
        let player = rig.player()
        player.start()
        try await rig.queueState.log.waitForCalls(1) { $0 == .libraryTracks }

        player.playTracks([Rig.track("x")], startIndex: 0)
        await eventually { rig.engine.loads.count == 1 }
        await gate.open()
        await settle()

        #expect(player.snapshot.queue.map(\.key) == ["x"])
        #expect(rig.engine.loads.count == 1)
    }

    @Test("the saved position goes to the engine in the load, and play before ready never moves it")
    func savedPositionHeldUntilReady() async {
        let rig = Rig()
        let saved = saved(currentTrack: Rig.track("b"))
        await rig.queueState.onLoad { .success(saved) }
        await rig.queueState.onLibraryTracks { Self.library(["a", "b", "c"]) }
        let player = rig.player()

        player.start()
        await eventually { player.snapshot.queue.count == 3 }
        await eventually { rig.engine.loads.count == 1 }
        player.resume()
        await settle()

        #expect(rig.engine.loads.map(\.startMs) == [12_000])
        let before = rig.engine.calls.count
        #expect(rig.engine.calls.last == .play)
        #expect(!rig.engine.calls.contains { if case .seek = $0 { true } else { false } })
        #expect(player.snapshot.positionMs == 12_000)

        rig.engine.emit(.state(.ready))
        rig.engine.emit(.time(positionMs: 12_400))
        #expect(player.snapshot.positionMs == 12_400)
        #expect(rig.engine.calls.count == before)
    }

    @Test("nothing saved leaves the player empty, and start twice asks once")
    func nothingSaved() async throws {
        let rig = Rig()
        let player = rig.player()
        player.start()
        player.start()
        try await rig.queueState.log.waitForCalls(1) { $0 == .load }
        await settle()

        #expect(player.snapshot == .idle)
        #expect(await rig.queueState.log.count { $0 == .load } == 1)
        #expect(player.restoreFailure == nil)
    }

    @Test("a restore that fails says why, and leaves the player empty")
    func restoreFails() async {
        let rig = Rig()
        await rig.queueState.onLoad { .failure(.offline) }
        let player = rig.player()
        player.start()
        await eventually { player.restoreFailure == .offline }
        #expect(player.snapshot == .idle)
    }

    @Test("the queue is not saved while it is still being restored")
    func notSavedWhileRestoring() async throws {
        let rig = Rig()
        let gate = Gate()
        let saved = saved(currentTrack: Rig.track("b"))
        await rig.queueState.onLoad { .success(saved) }
        await rig.queueState.onLibraryTracks {
            await gate.pass()
            return Self.library(["a", "b", "c"])
        }
        let player = rig.player()
        player.start()
        await eventually { rig.engine.loads.count == 1 }
        try await rig.queueState.log.waitForCalls(1) { $0 == .libraryTracks }

        player.flush()
        await settle()
        let saves = await rig.queueState.log.calls.filter {
            if case .save = $0 { return true }
            return false
        }
        #expect(saves.isEmpty)
        await gate.open()
    }
}
