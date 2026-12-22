import AltuneSearch
import Testing

@Suite(
    "A ready track plays from the library, else its preview, else nothing", .timeLimit(.minutes(1)))
struct PlayRequestTests {
    @Test("a ready track plays from the library, else its preview, else nothing")
    func playback() throws {
        let ready = Fixture.track("t1", owned: Fixture.owned(.ready))
        let preview = Fixture.track("t2", preview: true)
        let track = try #require(ready.playableTrack)

        #expect(
            PlayRequest.hit(ready, from: "s1")
                == .library(tracks: [track.found(in: "s1")]))
        #expect(
            PlayRequest.hit(preview, from: nil)
                == .preview(url: try #require(preview.previewURL), title: preview.title))
        #expect(PlayRequest.hit(Fixture.track("t3"), from: nil) == nil)
        #expect(PlayRequest.tracks([], from: nil) == nil)
    }
}
