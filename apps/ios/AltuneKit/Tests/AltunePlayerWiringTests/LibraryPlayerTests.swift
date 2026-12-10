import AltuneAuthTesting
import AltuneLibrary
import AltunePlayback
import AltunePlaybackTesting
import AltunePlayerWiring
import AltuneShared
import AltuneTelemetryTesting
import Foundation
import Testing

@MainActor
private struct Rig {
    static let start = Date(timeIntervalSince1970: 1_800_000_000)

    let engine = FakePlayerEngine()

    func player() -> PlayerController {
        let wall = ManualWallClock(start: Self.start)
        let time = ManualTime()
        let servers = PlaybackServers(
            urls: FakeAudioURLServer(expiresAt: Self.start.addingTimeInterval(3_600)),
            queueState: FakeQueueStateServer(), recovery: FakeAudioRecoveryServer(),
            lyrics: FakeLyricsServer(), playStarts: RecordingPlayStartSink())
        return PlaybackFeature(
            servers: servers, wallClock: wall, clock: time, timers: time,
            probes: PlayProbes(launchedAtMs: 0, isSessionRenewing: { false }),
            newSeed: { 1 }
        ).makePlayer(engine: engine)
    }

    func settle() async {
        for _ in 0..<200 { await Task.yield() }
    }
}

private func entry(_ id: String) -> LibraryEntry {
    LibraryEntry(id: id, title: "Song \(id)", artist: "Artist", durationSeconds: 200)
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct LibraryPlayerTests {
    @Test("a tapped track starts the queue of its list at that track")
    func playsFromTheTappedTrack() async {
        let rig = Rig()
        let player = rig.player()
        let list = [entry("a"), entry("b"), entry("c")]

        let notice = LibraryPlayer(player: player).play(list[1], in: list)
        await rig.settle()

        #expect(notice == nil)
        #expect(player.snapshot.queue.map(\.key) == ["a", "b", "c"])
        #expect(player.snapshot.current?.key == "b")
        #expect(rig.engine.loads.first?.url.absoluteString == "https://audio.altune.test/b.m4a")
    }

    @Test("play all starts at the first track")
    func playsAll() async {
        let rig = Rig()
        let player = rig.player()

        _ = LibraryPlayer(player: player).play(all: [entry("a"), entry("b")])
        await rig.settle()

        #expect(player.snapshot.current?.key == "a")
        #expect(!player.snapshot.shuffled)
    }

    @Test("shuffle queues every track in a shuffled order")
    func shuffles() async {
        let rig = Rig()
        let player = rig.player()
        let list = [entry("a"), entry("b"), entry("c"), entry("d")]

        _ = LibraryPlayer(player: player).shuffle(list)
        await rig.settle()

        #expect(player.snapshot.shuffled)
        #expect(Set(player.snapshot.queue.map(\.key)) == ["a", "b", "c", "d"])
    }

    @Test("shuffle starts from the track the random source picks, not always the first")
    func shuffleStartsAtTheRandomPick() async {
        let rig = Rig()
        let player = rig.player()
        let list = [entry("a"), entry("b"), entry("c"), entry("d")]

        _ = LibraryPlayer(player: player, randomStart: { _ in 2 }).shuffle(list)
        await rig.settle()

        #expect(player.snapshot.queue.first?.key == "c")
        #expect(player.snapshot.shuffled)
    }

    @Test("add to queue appends after what is queued and says so")
    func addsToTheQueue() async {
        let rig = Rig()
        let player = rig.player()
        let library = LibraryPlayer(player: player)
        _ = library.play(all: [entry("a")])
        await rig.settle()

        let one = library.addToQueue([entry("b")])
        let two = library.addToQueue([entry("c"), entry("d")])

        #expect(one == "Added to your queue.")
        #expect(two == "Added 2 tracks to your queue.")
        #expect(player.snapshot.queue.map(\.key) == ["a", "b", "c", "d"])
    }

    @Test("a library track becomes a queue entry with its title, artist and length")
    func queueTrackFromEntry() {
        let track = QueueTrack(entry("a"))

        #expect(track.key == "a")
        #expect(track.trackID == "a")
        #expect(track.title == "Song a")
        #expect(track.artist == "Artist")
        #expect(track.durationSeconds == 200)
    }
}
