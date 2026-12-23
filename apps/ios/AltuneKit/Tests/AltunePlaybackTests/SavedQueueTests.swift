import AltunePlayback
import AltunePlaybackTesting
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

private func isSave(_ call: FakeQueueStateServer.Call) -> Bool {
    if case .save = call { return true }
    return false
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct SavedQueueTests {
    private func saves(_ rig: Rig) async -> [QueueToSave] {
        await rig.queueState.log.calls.compactMap {
            if case .save(let queue) = $0 { return queue }
            return nil
        }
    }

    private func settle() async {
        for _ in 0..<50 { await Task.yield() }
    }

    @Test("the queue is saved 1.5 seconds after it changes, with its ids, index and position")
    func savesAfterDelay() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"])
        #expect(await saves(rig).isEmpty)

        rig.time.advance(byMs: 1_499)
        await settle()
        #expect(await saves(rig).isEmpty)
        rig.time.advance(byMs: 1)
        try await rig.queueState.log.waitForCalls(1, matching: isSave)

        #expect(
            await saves(rig) == [
                QueueToSave(
                    trackIDs: ["a", "b"], naturalOrder: ["a", "b"], currentIndex: 0, positionMs: 0,
                    shuffled: false, repeatMode: .off)
            ])
    }

    @Test("changes made while a save waits go out together")
    func joins() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"])
        player.cycleRepeat()
        rig.time.advance(byMs: 1_500)
        try await rig.queueState.log.waitForCalls(1, matching: isSave)
        await settle()

        let sent = await saves(rig)
        #expect(sent.count == 1)
        #expect(sent.first?.repeatMode == .all)
    }

    @Test("pausing saves at once, with the position, and the same content is never sent twice")
    func pauseFlushes() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.time(positionMs: 7_000))

        player.pause()
        try await rig.queueState.log.waitForCalls(1, matching: isSave)
        #expect(await saves(rig).first?.positionMs == 7_000)

        player.flush()
        player.cycleRepeat()
        rig.time.advance(byMs: 1_500)
        try await rig.queueState.log.waitForCalls(2, matching: isSave)
        await settle()
        let sent = await saves(rig)
        #expect(sent.count == 2)
        #expect(sent.last?.repeatMode == .all)
    }

    @Test("flushing and waiting returns only after the server has the queue")
    func flushAndWait() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.time(positionMs: 9_000))

        await player.flushAndWait()

        #expect(await saves(rig).last?.positionMs == 9_000)
    }

    @Test(
        "[PUT /v1/playback/queue-state/position] playing saves only the position again every 30 seconds"
    )
    func positionTicks() async throws {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.time.advance(byMs: 1_500)
        try await rig.queueState.log.waitForCalls(1, matching: isSave)

        rig.time.advance(byMs: 30_000)
        rig.engine.emit(.time(positionMs: 31_000))
        rig.time.advance(byMs: 1_500)
        try await rig.queueState.log.waitForCalls(1) { call in
            if case .savePosition = call { return true }
            return false
        }
        #expect(await saves(rig).count == 1)
        #expect(
            await rig.queueState.log.calls.last
                == .savePosition(QueuePosition(currentIndex: 0, trackID: "a", positionMs: 31_000)))
    }

    @Test("a preview is not saved, and a queue of previews saves nothing")
    func previewsAreLeftOut() async throws {
        let rig = Rig()
        let player = rig.player()
        let url = try #require(URL(string: "https://previews.altune.test/p.mp3"))
        player.playTracks(
            [Rig.track("a"), .preview(url: url, title: "Clip"), Rig.track("b")], startIndex: 2)
        await eventually { rig.engine.loads.count == 1 }
        rig.time.advance(byMs: 1_500)
        try await rig.queueState.log.waitForCalls(1, matching: isSave)
        let saved = await saves(rig).first
        #expect(saved?.trackIDs == ["a", "b"])
        #expect(saved?.currentIndex == 1)

        let other = rig.player()
        other.playTracks([.preview(url: url, title: "Clip")], startIndex: 0)
        await eventually { rig.engine.loads.count == 2 }
        other.flush()
        await settle()
        #expect(await saves(rig).count == 1)
    }

    @Test("a failed save is shown, tried again on the next change, and cleared when it works")
    func failedSave() async throws {
        let rig = Rig()
        await rig.queueState.onSave { _ in .failure(.offline) }
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.time.advance(byMs: 1_500)
        await eventually { player.queueSaveFailure == .offline }

        await rig.queueState.onSave { _ in .success(()) }
        player.cycleRepeat()
        rig.time.advance(byMs: 1_500)
        await eventually { player.queueSaveFailure == nil }
        #expect(await saves(rig).count == 2)
    }

    @Test("a change during a save makes one more save after it")
    func changeDuringSave() async throws {
        let rig = Rig()
        let gate = Gate()
        await rig.queueState.onSave { _ in
            await gate.pass()
            return .success(())
        }
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.time.advance(byMs: 1_500)
        try await rig.queueState.log.waitForCalls(1, matching: isSave)

        player.cycleRepeat()
        rig.time.advance(byMs: 1_500)
        await settle()
        #expect(await saves(rig).count == 1)

        await gate.open()
        try await rig.queueState.log.waitForCalls(2, matching: isSave)
        #expect(await saves(rig).last?.repeatMode == .all)
    }

    @Test("signing out before a save has begun leaves saving on for the next person")
    func resetBeforeSaveBegins() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])

        player.flush()
        player.reset()
        await settle()
        await rig.play(player, ["b"])
        rig.time.advance(byMs: 1_500)
        await settle()

        #expect(await saves(rig).last?.trackIDs == ["b"])
    }

    @Test("signing out abandons a save in flight, so the next person is not shown its failure")
    func resetAbandons() async throws {
        let rig = Rig()
        let gate = Gate()
        await rig.queueState.onSave { _ in
            await gate.pass()
            return .failure(.offline)
        }
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.time.advance(byMs: 1_500)
        try await rig.queueState.log.waitForCalls(1, matching: isSave)

        player.reset()
        await gate.open()
        await settle()
        #expect(player.queueSaveFailure == nil)
    }
}
