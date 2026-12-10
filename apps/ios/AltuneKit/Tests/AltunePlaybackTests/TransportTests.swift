import AltunePlayback
import AltunePlaybackTesting
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct TransportTests {
    @Test("playing a list loads the chosen track from its presigned url and starts it")
    func playTracks() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b", "c"], from: 1)

        #expect(rig.engine.loads.first?.url.absoluteString == "https://audio.altune.test/b.m4a")
        #expect(rig.engine.loads.first?.autoplay == true)
        #expect(rig.engine.loads.first?.startMs == 0)
        #expect(player.snapshot.current?.key == "b")
        #expect(player.snapshot.currentIndex == 1)
        #expect(player.snapshot.phase == .loading)
        rig.engine.emit(.state(.playing))
        #expect(player.snapshot.phase == .playing)
        #expect(player.nowPlaying?.isPlaying == true)
    }

    @Test("a preview plays from its own url and asks the server for nothing")
    func preview() async throws {
        let rig = Rig()
        let player = rig.player()
        let url = try #require(URL(string: "https://previews.altune.test/p.mp3"))
        player.playTracks([.preview(url: url, title: "Clip")], startIndex: 0)
        await eventually { rig.engine.loads.count == 1 }

        #expect(rig.engine.loads.first?.url == url)
        #expect(await rig.urls.log.calls.isEmpty)
    }

    @Test("pause stops the sound and play resumes the loaded source without loading again")
    func pauseAndResume() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))

        player.pause()
        #expect(rig.engine.count(of: .pause) == 1)
        #expect(player.snapshot.phase == .paused)

        player.resume()
        #expect(rig.engine.count(of: .play) == 1)
        #expect(rig.engine.loads.count == 1)
        #expect(player.snapshot.phase == .loading)
    }

    @Test("a pause from the lock screen shows as paused")
    func enginePause() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.state(.paused))
        #expect(player.snapshot.phase == .paused)
    }

    @Test("buffering shows as loading and playing again clears it")
    func buffering() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.state(.buffering))
        #expect(player.snapshot.phase == .loading)
        rig.engine.emit(.state(.playing))
        #expect(player.snapshot.phase == .playing)
    }

    @Test("seek moves the engine and the shown position, and is held inside the track")
    func seek() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a"])

        player.seek(toMs: 50_000)
        #expect(rig.engine.calls.contains(.seek(50_000)))
        #expect(player.snapshot.positionMs == 50_000)
        player.seek(toMs: -5)
        #expect(player.snapshot.positionMs == 0)
        player.seek(toMs: 99_999_999)
        #expect(player.snapshot.positionMs == 200_000)
    }

    @Test("a seek before the audio has arrived starts the track over at that position")
    func seekWhileLoading() async {
        let rig = Rig()
        let player = rig.player()
        player.playTracks([Rig.track("a")], startIndex: 0)
        player.seek(toMs: 5_000)
        await eventually { rig.engine.loads.count >= 1 }

        #expect(rig.engine.loads.last?.startMs == 5_000)
        #expect(rig.engine.loads.count == 1)
    }

    @Test("a seek with nothing queued does nothing")
    func seekNothing() {
        let rig = Rig()
        let player = rig.player()
        player.seek(toMs: 5_000)
        #expect(rig.engine.calls.isEmpty)
        #expect(player.snapshot == .idle)
    }

    @Test("next and previous move through the queue and load each track")
    func skips() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b", "c"])

        player.skipNext()
        await eventually { rig.engine.loads.count == 2 }
        #expect(rig.engine.loads[1].url.absoluteString == "https://audio.altune.test/b.m4a")
        #expect(player.snapshot.currentIndex == 1)

        player.skipPrevious()
        await eventually { rig.engine.loads.count == 3 }
        #expect(player.snapshot.current?.key == "a")
    }

    @Test("previous after three seconds restarts the track instead of going back")
    func restartOnPrevious() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"], from: 1)
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.time(positionMs: 3_001))

        player.skipPrevious()
        #expect(rig.engine.calls.contains(.seek(0)))
        #expect(player.snapshot.current?.key == "b")
        #expect(player.snapshot.positionMs == 0)
    }

    @Test("next on the last track with repeat off does nothing")
    func nextAtEnd() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"], from: 1)
        player.skipNext()
        #expect(player.snapshot.current?.key == "b")
        #expect(rig.engine.loads.count == 1)
    }

    @Test("a track that ends moves on, and the last one leaves the player ended")
    func ends() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"])
        rig.engine.emit(.state(.playing))

        rig.engine.emit(.state(.ended))
        await eventually { rig.engine.loads.count == 2 }
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.state(.ended))
        #expect(player.snapshot.phase == .ended)
        #expect(player.snapshot.current?.key == "b")

        player.toggle()
        await eventually { rig.engine.loads.count == 3 }
        #expect(rig.engine.loads[2].url.absoluteString == "https://audio.altune.test/b.m4a")
    }

    @Test("repeat all wraps to the first track")
    func repeatAll() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"], from: 1)
        player.cycleRepeat()
        #expect(player.snapshot.repeatMode == .all)
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.state(.ended))
        await eventually { rig.engine.loads.count == 2 }
        #expect(player.snapshot.current?.key == "a")
    }

    @Test("repeat one plays the same loaded track again without loading it")
    func repeatOne() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"])
        player.cycleRepeat()
        player.cycleRepeat()
        #expect(player.snapshot.repeatMode == .one)
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.state(.ended))

        #expect(rig.engine.calls.suffix(2) == [.seek(0), .play])
        #expect(rig.engine.loads.count == 1)
        #expect(player.snapshot.current?.key == "a")
        player.cycleRepeat()
        #expect(player.snapshot.repeatMode == .off)
    }

    @Test("speed and volume reach the engine, and values the app does not offer are ignored")
    func rateAndVolume() {
        let rig = Rig()
        let player = rig.player()
        player.setRate(1.5)
        #expect(rig.engine.rate == 1.5)
        #expect(player.snapshot.rate == 1.5)
        player.setRate(3)
        #expect(rig.engine.rate == 1.5)

        player.setVolume(0.4)
        #expect(player.snapshot.volume == 0.4)
        player.setVolume(7)
        #expect(rig.engine.volume == 1)
        player.setVolume(.nan)
        #expect(rig.engine.volume == 0)
    }

    @Test("every remote command does what the screen button does")
    func remoteCommands() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b", "c"])
        rig.engine.emit(.state(.playing))

        player.handle(.pause)
        #expect(player.snapshot.phase == .paused)
        player.handle(.play)
        #expect(player.snapshot.phase == .loading)
        player.handle(.togglePlayPause)
        #expect(player.snapshot.phase == .paused)
        player.handle(.seek(positionMs: 60_000))
        #expect(player.snapshot.positionMs == 60_000)
        player.handle(.seek(positionMs: 99_999_999))
        #expect(player.snapshot.positionMs == 200_000)

        player.handle(.next)
        await eventually { rig.engine.loads.count == 2 }
        #expect(player.snapshot.current?.key == "b")
        player.handle(.previous)
        await eventually { rig.engine.loads.count == 3 }
        #expect(player.snapshot.current?.key == "a")
    }

    @Test("the lock screen shows the playing track, its position, and a rate of 0 while paused")
    func nowPlaying() async {
        let rig = Rig()
        let player = rig.player()
        #expect(player.nowPlaying == nil)
        await rig.play(player, ["a"])
        player.setRate(1.5)
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.time(positionMs: 8_000))

        #expect(
            player.nowPlaying
                == NowPlayingSnapshot(
                    title: "Song a", artist: "Artist", artworkURL: nil, durationMs: 200_000,
                    elapsedMs: 8_000, isPlaying: true, playbackRate: 1.5))
        player.pause()
        #expect(player.nowPlaying?.isPlaying == false)
        #expect(player.nowPlaying?.playbackRate == 0)
    }

    @Test("sign-out stops the sound and puts everything back")
    func reset() async {
        let rig = Rig()
        let player = rig.player()
        await rig.play(player, ["a", "b"])
        player.setRate(2)
        player.setVolume(0.5)
        player.startSleep(minutes: 15)

        player.reset()

        #expect(player.snapshot == .idle)
        #expect(rig.engine.rate == 1)
        #expect(rig.engine.volume == 1)
        #expect(rig.engine.hasSource == false)
        #expect(rig.time.pending == 0)
    }
}
