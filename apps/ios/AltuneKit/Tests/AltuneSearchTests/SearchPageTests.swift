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
}
