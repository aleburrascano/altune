import AltuneSearch
import Foundation
import Testing

@Suite(
    "A ready track plays from the library, else its preview, else nothing", .timeLimit(.minutes(1)))
struct PlayRequestTests {
    @Test("a ready track plays from the library, else its preview, else nothing")
    func playback() throws {
        let ready = Fixture.track("t1", owned: Fixture.owned(.ready))
        let preview = Fixture.track("t2") { $0.preview = true }
        let track = PlayTrack(trackID: "u1", title: "Song t1") {
            $0.artist = "Daft Punk"
            $0.artworkURL = URL(string: "https://img.altune.test/t1.jpg")
            $0.durationSeconds = 245
            $0.searchID = "s1"
        }

        #expect(PlayRequest.hit(ready, from: "s1") == .library(tracks: [track]))
        #expect(
            PlayRequest.hit(preview, from: nil)
                == .preview(
                    url: try #require(URL(string: "https://preview.altune.test/t2.mp3")),
                    title: "Song t2"))
        #expect(PlayRequest.hit(Fixture.track("t3"), from: nil) == nil)
        #expect(PlayRequest.tracks([], from: nil) == nil)
    }
}
