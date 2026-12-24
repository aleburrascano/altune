import AltuneSearch
import Testing

@Suite(
    "A page without sections or a top result shows its results as a plain list",
    .timeLimit(.minutes(1)))
struct SearchPageTests {
    @Test("only a page with no sections and no top result shows plain results")
    func plainResults() {
        let hit = Fixture.track("t1")
        let plain = Fixture.page([hit])
        let sectioned = Fixture.page([hit]) {
            $0.sections = [HitSection(kind: .track, hasMore: false, items: [hit])]
        }
        let topped = SearchPage(query: "daft") {
            $0.topResult = hit
            $0.results = [hit]
        }

        #expect(plain.plainResults == [hit])
        #expect(sectioned.plainResults.isEmpty)
        #expect(topped.plainResults.isEmpty)
    }

    @Test("only a partial page says some results may be missing")
    func partialNotice() {
        #expect(
            Fixture.page([]) { $0.isPartial = true }.partialNotice
                == "Some results may be missing. A music source did not answer in time. "
                + "Search again in a moment.")
        #expect(Fixture.page([]).partialNotice == nil)
    }

    @Test("the top result is the hit with the top result's signature")
    func isTop() {
        let top = Hit(kind: .track, title: "Top") { $0.resultSignature = "sig-top" }
        let other = Hit(kind: .track, title: "Other") { $0.resultSignature = "sig-other" }
        let unsigned = Hit(kind: .track, title: "Unsigned")
        let page = SearchPage(query: "daft") {
            $0.topResult = top
            $0.results = [top, other]
        }

        #expect(page.isTop(top))
        #expect(!page.isTop(other))
        #expect(!Fixture.page([top]).isTop(top))
        #expect(
            !SearchPage(query: "daft") {
                $0.topResult = unsigned
                $0.results = [unsigned]
            }.isTop(unsigned))
    }

    @Test("a page shows its results, top result and section items")
    func shownHits() {
        let top = Fixture.track("t1")
        let album = Fixture.album("a1")
        let page = SearchPage(query: "daft") {
            $0.topResult = top
            $0.sections = [HitSection(kind: .album, hasMore: false, items: [album])]
            $0.results = [top]
        }

        #expect(page.shownHits == [top, top, album])
    }
}

extension SearchPageTests {
    @Test(
        "pages read again replace the old ones and keep those loaded meanwhile, unless fewer came back"
    )
    func refreshed() {
        let old = [
            Fixture.page([Fixture.track("t1")]),
            Fixture.page([Fixture.track("t2")]) { $0.offset = 1 },
        ]
        let meanwhile = old + [Fixture.page([Fixture.track("t3")]) { $0.offset = 2 }]
        let fresh = [
            Fixture.page([Fixture.track("n1")]),
            Fixture.page([Fixture.track("n2")]) { $0.offset = 1 },
        ]

        #expect(meanwhile.refreshed(with: fresh, asked: 2) == fresh + [meanwhile[2]])
        #expect(meanwhile.refreshed(with: [fresh[0]], asked: 2) == [fresh[0]])
    }

    @Test("a next page goes after the pages already loaded")
    func pageAdded() {
        let first = Fixture.page([Fixture.track("t1")]) {
            $0.hasMore = true
            $0.searchID = "s-1"
        }
        let second = Fixture.page([Fixture.track("t2")]) {
            $0.offset = 1
            $0.searchID = "s-1"
        }

        #expect([first].adding(second) == [first, second])
    }
}
