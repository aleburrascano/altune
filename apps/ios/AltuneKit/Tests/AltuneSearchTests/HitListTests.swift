import AltuneSearch
import Testing

@Suite("An artist's content holds its top tracks and albums as rows", .timeLimit(.minutes(1)))
struct HitListTests {
    @Test("the artist's rows are the top tracks, then the albums")
    func hits() {
        let track = Fixture.track("t1")
        let album = Fixture.album("a1")
        let content = ArtistContent(
            topTracks: HitList(items: [track]), albums: HitList(items: [album]))

        #expect(content.hits == [track, album])
    }
}
