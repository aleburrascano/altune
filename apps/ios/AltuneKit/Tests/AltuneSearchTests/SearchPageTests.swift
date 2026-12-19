import AltuneSearch
import Testing

@Suite("A page without sections or a top result shows its results as a plain list")
struct SearchPageTests {
    @Test("only a page with no sections and no top result shows plain results")
    func plainResults() {
        let hit = Fixture.track("t1")
        let plain = Fixture.page([hit])
        let sectioned = Fixture.page(
            [hit], sections: [HitSection(kind: .track, hasMore: false, items: [hit])])
        let topped = SearchPage(query: "daft", topResult: hit, results: [hit])

        #expect(plain.plainResults == [hit])
        #expect(sectioned.plainResults.isEmpty)
        #expect(topped.plainResults.isEmpty)
    }

    @Test("only a partial page says some results may be missing")
    func partialNotice() {
        #expect(Fixture.page([], partial: true).partialNotice != nil)
        #expect(Fixture.page([]).partialNotice == nil)
    }

    @Test("the top result is the hit with the top result's signature")
    func isTop() {
        let top = Hit(kind: .track, title: "Top", resultSignature: "sig-top")
        let other = Hit(kind: .track, title: "Other", resultSignature: "sig-other")
        let unsigned = Hit(kind: .track, title: "Unsigned")
        let page = SearchPage(query: "daft", topResult: top, results: [top, other])

        #expect(page.isTop(top))
        #expect(!page.isTop(other))
        #expect(!Fixture.page([top]).isTop(top))
        #expect(
            !SearchPage(query: "daft", topResult: unsigned, results: [unsigned]).isTop(unsigned))
    }

    @Test("a page is tracked by its search id only when it has one")
    func trackedID() {
        #expect(Fixture.page([]).trackedID == "search-1")
        #expect(Fixture.page([], searchID: "").trackedID == nil)
        #expect(Fixture.page([], searchID: nil).trackedID == nil)
    }

    @Test("a page shows its results, top result and section items")
    func shownHits() {
        let top = Fixture.track("t1")
        let album = Fixture.album("a1")
        let page = SearchPage(
            query: "daft", topResult: top,
            sections: [HitSection(kind: .album, hasMore: false, items: [album])], results: [top])

        #expect(page.shownHits == [top, top, album])
    }
}
