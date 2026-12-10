import AltunePlayback
import AltunePlaybackTesting
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct QueueEditingTests {
    @Test("shuffle uses the seeded order, keeps the playing track first, and unshuffle undoes it")
    func shuffle() async {
        let rig = Rig()
        let player = rig.player(seed: 42)
        await rig.play(player, ["a", "b", "c", "d", "e"])

        player.toggleShuffle()
        #expect(player.snapshot.queue.map(\.key) == ["a", "b", "e", "c", "d"])
        #expect(player.snapshot.shuffled)
        #expect(player.snapshot.currentIndex == 0)
        #expect(rig.engine.loads.count == 1)

        player.toggleShuffle()
        #expect(player.snapshot.queue.map(\.key) == ["a", "b", "c", "d", "e"])
        #expect(!player.snapshot.shuffled)
    }

    @Test("play next, add to queue and jump change the queue the way the rules say")
    func queueOperations() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"])

        player.playNext([Rig.track("x"), Rig.track("y")])
        #expect(player.snapshot.queue.map(\.key) == ["a", "x", "y", "b"])
        player.enqueue([Rig.track("z")])
        #expect(player.snapshot.queue.map(\.key) == ["a", "x", "y", "b", "z"])
        player.moveEntry(from: 4, to: 1)
        #expect(player.snapshot.queue.map(\.key) == ["a", "z", "x", "y", "b"])

        player.jump(to: 3)
        await eventually { rig.engine.loads.count == 2 }
        #expect(player.snapshot.current?.key == "y")
        player.jump(to: 99)
        #expect(player.snapshot.current?.key == "y")
    }

    @Test("toggle pauses a playing track and starts a paused one")
    func toggle() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))

        player.toggle()
        #expect(player.snapshot.phase == .paused)
        player.toggle()
        #expect(player.snapshot.phase == .loading)
    }

    @Test("adding to an empty queue starts playing it")
    func enqueueEmpty() async {
        let rig = Rig()
        let player = rig.player()
        player.enqueue([Rig.track("a")])
        await eventually { rig.engine.loads.count == 1 }
        #expect(player.snapshot.current?.key == "a")

        let other = rig.player()
        other.playNext([Rig.track("b")])
        await eventually { rig.engine.loads.count == 2 }
        #expect(other.snapshot.current?.key == "b")
    }

    @Test("removing the playing track loads the next, another changes nothing, the last stops")
    func remove() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b", "c"])

        player.removeEntry(at: 2)
        #expect(player.snapshot.queue.map(\.key) == ["a", "b"])
        #expect(rig.engine.loads.count == 1)

        player.removeEntry(at: 0)
        await eventually { rig.engine.loads.count == 2 }
        #expect(player.snapshot.current?.key == "b")

        player.removeEntry(at: 0)
        #expect(player.snapshot == .idle)
        #expect(rig.engine.hasSource == false)
        player.removeEntry(at: 5)
        #expect(player.snapshot == .idle)
    }
}
