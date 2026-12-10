import AltunePlayback
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct PlayerDisplayTests {
    private static let ada = QueueTrack.library(id: "a", title: "Song A", artist: "Ada")

    private func snapshot(
        phase: PlayerPhase = .playing,
        failure: PlayFailure? = nil,
        queueCount: Int = 3,
        index: Int = 1,
        repeatMode: RepeatMode = .off,
        positionMs: Int = 0,
        track: QueueTrack? = ada
    ) -> PlayerSnapshot {
        var value = PlayerSnapshot.idle
        value.current = track
        value.phase = phase
        value.failure = failure
        value.queue = (0..<queueCount).map {
            QueueTrack.library(id: "t\($0)", title: "T\($0)", artist: "X")
        }
        value.currentIndex = index
        value.repeatMode = repeatMode
        value.positionMs = positionMs
        return value
    }

    @Test("the center button pauses while playing, plays while paused, replays a finished track")
    func control() {
        #expect(snapshot(phase: .playing).control == .pause)
        #expect(snapshot(phase: .loading).control == .pause)
        #expect(snapshot(phase: .paused).control == .play)
        #expect(snapshot(phase: .idle).control == .play)
        #expect(snapshot(phase: .ended).control == .replay)
    }

    @Test("a failed fetch offers retry and a track that cannot be played offers skip")
    func failureControl() {
        #expect(snapshot(phase: .failed, failure: .request(.offline)).control == .retry)
        #expect(snapshot(phase: .failed, failure: .unplayable).control == .skip)
        #expect(snapshot(phase: .failed, failure: nil).control == .retry)
        #expect(PlayerControl.skip.label == "Skip track")
        #expect(PlayerControl.replay.label == "Play again")
    }

    @Test("next is available until the end of the queue, and always with repeat all")
    func next() {
        #expect(snapshot(queueCount: 3, index: 1).hasNext)
        #expect(!snapshot(queueCount: 3, index: 2).hasNext)
        #expect(snapshot(queueCount: 3, index: 2, repeatMode: .all).hasNext)
        #expect(!snapshot(queueCount: 0, index: -1, repeatMode: .all).hasNext)
    }

    @Test("previous goes back a track, or restarts one that has played for more than three seconds")
    func previous() {
        #expect(snapshot(index: 1).canGoPrevious)
        #expect(!snapshot(index: 0, positionMs: 3_000).canGoPrevious)
        #expect(snapshot(index: 0, positionMs: 3_001).canGoPrevious)
        #expect(snapshot(index: 0, repeatMode: .all).canGoPrevious)
    }

    @Test("the status says preview, finished or error, with the tone the Expo player gives it")
    func status() throws {
        let url = try #require(URL(string: "https://previews.altune.test/p.mp3"))
        let clip = QueueTrack.preview(url: url, title: "Clip")
        #expect(snapshot().statusLabel == "Now Playing")
        #expect(snapshot().statusTone == .normal)
        #expect(snapshot(track: clip).statusLabel == "Preview")
        #expect(snapshot(track: clip).statusTone == .warning)
        #expect(snapshot(phase: .ended).statusLabel == "Finished")
        #expect(snapshot(phase: .ended, track: clip).statusLabel == "Preview ended")
        #expect(snapshot(phase: .ended).statusTone == .warning)
        #expect(snapshot(phase: .failed, failure: .unplayable).statusLabel == "Error")
        #expect(snapshot(phase: .failed, failure: .unplayable).statusTone == .error)
    }

    @Test("the mini player's second line is the artist, the ending, or the failure")
    func miniSubtitle() {
        #expect(snapshot().miniSubtitle == "Ada")
        #expect(snapshot(phase: .ended).miniSubtitle == "Finished")
        #expect(
            snapshot(phase: .failed, failure: .unplayable).miniSubtitle
                == "This track can't be played.")
        #expect(snapshot(phase: .failed, failure: nil).miniSubtitle == "Playback error")
        #expect(snapshot(track: nil).miniSubtitle.isEmpty)
        #expect(snapshot().miniDescription == "Now playing: Song A by Ada")
    }

    @Test("up next lists the tracks after the current one with their place in the queue")
    func upNext() {
        let upcoming = snapshot(queueCount: 4, index: 1).upNext
        #expect(upcoming.map(\.index) == [2, 3])
        #expect(upcoming.map(\.track.title) == ["T2", "T3"])
        #expect(snapshot(queueCount: 4, index: 3).upNext.isEmpty)
        #expect(snapshot(queueCount: 0, index: -1).upNext.isEmpty)
    }
}
