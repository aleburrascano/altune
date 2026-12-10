import AltunePlayback
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct PresentationTests {
    @Test("a time is minutes and two-digit seconds, and never below zero")
    func clock() {
        #expect(PlaybackDisplay.clock(ms: 0) == "0:00")
        #expect(PlaybackDisplay.clock(ms: 5_999) == "0:05")
        #expect(PlaybackDisplay.clock(ms: 65_000) == "1:05")
        #expect(PlaybackDisplay.clock(ms: 3_725_000) == "62:05")
        #expect(PlaybackDisplay.clock(ms: -4_000) == "0:00")
    }

    @Test("the time left shows with a minus and is empty when the length is not known")
    func remaining() {
        #expect(PlaybackDisplay.remaining(positionMs: 83_000, durationMs: 215_000) == "-2:12")
        #expect(PlaybackDisplay.remaining(positionMs: 300_000, durationMs: 215_000) == "-0:00")
        #expect(PlaybackDisplay.remaining(positionMs: 5_000, durationMs: 0) == "")
    }

    @Test("a queued track's length is empty until it is known")
    func length() {
        #expect(PlaybackDisplay.length(seconds: 215) == "3:35")
        #expect(PlaybackDisplay.length(seconds: nil) == "")
        #expect(PlaybackDisplay.length(seconds: 0) == "")
    }

    @Test("VoiceOver reads the position against the length")
    func positionDescription() {
        #expect(
            PlaybackDisplay.positionDescription(positionMs: 83_000, durationMs: 215_000)
                == "1:23 of 3:35")
        #expect(PlaybackDisplay.positionDescription(positionMs: 0, durationMs: 0) == "0:00")
    }

    @Test("progress stays between zero and one")
    func progress() {
        #expect(PlaybackDisplay.progress(positionMs: 50, durationMs: 200) == 0.25)
        #expect(PlaybackDisplay.progress(positionMs: 500, durationMs: 200) == 1)
        #expect(PlaybackDisplay.progress(positionMs: -5, durationMs: 200) == 0)
        #expect(PlaybackDisplay.progress(positionMs: 5, durationMs: 0) == 0)
    }

    @Test("a preview has no track id and a library track has")
    func preview() throws {
        let url = try #require(URL(string: "https://previews.altune.test/p.mp3"))
        #expect(QueueTrack.preview(url: url, title: "Clip").isPreview)
        #expect(!QueueTrack.library(id: "a", title: "A", artist: "Ada").isPreview)
    }

    @Test("only a failed fetch can be tried again")
    func retry() {
        #expect(PlayFailure.request(.offline).canRetry)
        #expect(!PlayFailure.unplayable.canRetry)
    }

    @Test("the first upcoming track cannot move up and the last cannot move down")
    func queueMenu() {
        #expect(
            QueueMenu.actions(queueIndex: 3, currentIndex: 2, queueLength: 6) == [
                .moveDown, .remove,
            ])
        #expect(
            QueueMenu.actions(queueIndex: 4, currentIndex: 2, queueLength: 6) == [
                .moveToTop, .moveUp, .moveDown, .remove,
            ])
        #expect(
            QueueMenu.actions(queueIndex: 5, currentIndex: 2, queueLength: 6) == [
                .moveToTop, .moveUp, .remove,
            ])
        #expect(QueueMenu.actions(queueIndex: 1, currentIndex: 0, queueLength: 2) == [.remove])
    }

    @Test("a move goes to the top of what is up next, one up, or one down")
    func queueMoves() {
        #expect(QueueMenu.destination(of: .moveToTop, queueIndex: 5, currentIndex: 2) == 3)
        #expect(QueueMenu.destination(of: .moveUp, queueIndex: 5, currentIndex: 2) == 4)
        #expect(QueueMenu.destination(of: .moveDown, queueIndex: 5, currentIndex: 2) == 6)
        #expect(QueueMenu.destination(of: .remove, queueIndex: 5, currentIndex: 2) == nil)
        #expect(QueueMenu.title(.remove) == "Remove from Queue")
    }

    @Test("clearing what is up next removes the last track first")
    func clearing() {
        #expect(QueueMenu.upcomingIndices(currentIndex: 1, queueLength: 5) == [4, 3, 2])
        #expect(QueueMenu.upcomingIndices(currentIndex: 4, queueLength: 5).isEmpty)
        #expect(QueueMenu.upcomingIndices(currentIndex: -1, queueLength: 0).isEmpty)
        #expect(QueueMenu.upNextLabel(count: 1) == "Up next · 1 track")
        #expect(QueueMenu.upNextLabel(count: 3) == "Up next · 3 tracks")
    }

    @Test("the lock screen's scrubber becomes a seek in whole milliseconds")
    func seekFromSeconds() {
        #expect(RemoteCommand.seek(seconds: 12.3456) == .seek(positionMs: 12_346))
        #expect(RemoteCommand.seek(seconds: -3) == .seek(positionMs: 0))
        #expect(RemoteCommand.seek(seconds: .nan) == .seek(positionMs: 0))
    }

    private func snapshot(
        title: String = "A",
        elapsedMs: Int = 0,
        playing: Bool = true,
        rate: Double = 1
    ) -> NowPlayingSnapshot {
        NowPlayingSnapshot(
            title: title, artist: "B", artworkURL: nil, durationMs: 200_000, elapsedMs: elapsedMs,
            isPlaying: playing, playbackRate: rate)
    }

    @Test("the lock screen is told of a change, a jump and the first track, not of each tick")
    func refresh() {
        let first = snapshot()
        #expect(first.needsRefresh(after: nil))
        #expect(!snapshot(elapsedMs: 250).needsRefresh(after: first))
        #expect(!snapshot(elapsedMs: 4_999).needsRefresh(after: first))
        #expect(snapshot(elapsedMs: 5_000).needsRefresh(after: first))
        #expect(snapshot(elapsedMs: 0).needsRefresh(after: snapshot(elapsedMs: 60_000)))
        #expect(snapshot(title: "C").needsRefresh(after: first))
        #expect(snapshot(playing: false, rate: 0).needsRefresh(after: first))
        #expect(snapshot(rate: 1.5).needsRefresh(after: first))
    }

    @Test("an error that wraps a url error is a network failure, and an undecodable file is not")
    func failure() {
        typealias Cause = EngineFailureRules.Cause
        let media = "AVFoundationErrorDomain"
        let url = "NSURLErrorDomain"
        let offline = [Cause(domain: media, code: -11800), Cause(domain: url, code: -1009)]
        let notDecodable = [Cause(domain: media, code: -11821), Cause(domain: url, code: -1)]
        #expect(EngineFailureRules.classify(offline) == .network)
        #expect(EngineFailureRules.classify([Cause(domain: media, code: -11821)]) == .decode)
        #expect(EngineFailureRules.classify([Cause(domain: media, code: -11828)]) == .decode)
        #expect(EngineFailureRules.classify(notDecodable) == .decode)
        #expect(EngineFailureRules.classify([Cause(domain: media, code: -11800)]) == .unknown)
        #expect(EngineFailureRules.classify([]) == .unknown)
    }
}
