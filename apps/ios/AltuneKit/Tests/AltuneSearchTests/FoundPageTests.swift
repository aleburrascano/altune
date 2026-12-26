import AltuneSearch
import Testing

@Suite(
    "A found page keeps the server's top result and sections of the kinds asked for",
    .timeLimit(.minutes(1)))
struct FoundPageTests {
    private let queen = Fixture.track("queen-song")
    private let album = Fixture.album("night-at-the-opera")
    private let artist = Fixture.artist("queen")
    private let otherSong = Fixture.track("other-song")

    private var sections: [HitSection] {
        [
            HitSection(kind: .track, hasMore: true, items: [otherSong]),
            HitSection(kind: .album, hasMore: false, items: [album]),
            HitSection(kind: .artist, hasMore: false, items: [artist]),
        ]
    }

    @Test("with no kind asked, the top result comes first and every section follows in order")
    func allKinds() {
        let page = SearchPage.found(
            query: "bohemian rhapsody", searchID: "s-1", top: queen, sections: sections, kinds: [])

        #expect(page.topResult == queen)
        #expect(page.sections == sections)
        #expect(page.results == [queen, otherSong, album, artist])
        #expect(page.searchID == "s-1")
    }

    @Test("with albums asked, only the album section is kept, and a song on top is not")
    func albumsOnly() {
        let page = SearchPage.found(
            query: "bohemian rhapsody", searchID: "s-1", top: queen, sections: sections,
            kinds: [.album])

        #expect(page.topResult?.kind == nil)
        #expect(page.sections == [HitSection(kind: .album, hasMore: false, items: [album])])
        #expect(page.results == [album])
    }

    @Test("with songs asked, a song on top stays on top")
    func songsKeepTheirTop() {
        let page = SearchPage.found(
            query: "bohemian rhapsody", searchID: nil, top: queen, sections: sections,
            kinds: [.track])

        #expect(page.topResult == queen)
        #expect(page.results == [queen, otherSong])
        #expect(page.searchID == nil)
    }
}
