import AltuneSearch
import Testing

@Suite("Each held page is read again with the request that first read it", .timeLimit(.minutes(1)))
struct PageRequestTests {
    @Test("the first page is asked fresh, a later one continues from the pages before it")
    func requestForPage() {
        let first = Fixture.page([Fixture.track("t1"), Fixture.track("t2")]) {
            $0.hasMore = true
            $0.searchID = "s"
        }
        let second = Fixture.page([Fixture.track("t3")]) {
            $0.offset = 2
            $0.searchID = "s"
        }
        let pages = [first, second]

        #expect(
            NextPage.request(forPageAt: 0, of: pages, query: "daft")
                == SearchRequest(query: "daft", limit: 20))
        #expect(
            NextPage.request(forPageAt: 1, of: pages, query: "daft")
                == SearchRequest(query: "daft", limit: 20) {
                    $0.offset = 2
                    $0.searchID = "s"
                })
    }

    @Test("a top match asks for one artist or song, never a page of results")
    func topMatchRequest() {
        #expect(
            NextPage.topMatchRequest(query: "Daft Punk")
                == SearchRequest(query: "Daft Punk", limit: 1) { $0.kinds = [.artist, .track] })
    }

    @Test("a page after the last one has no request")
    func noRequestAfterTheLast() {
        let only = Fixture.page([Fixture.track("t1")]) { $0.hasMore = false }

        #expect(NextPage.request(forPageAt: 1, of: [only, only], query: "daft") == nil)
    }

    @Test("a look reads again only the pages it wants, in page order")
    func pagePositions() {
        let pages = [
            Fixture.page([Fixture.track("t1")]) {
                $0.hasMore = true
                $0.searchID = "s-1"
            },
            Fixture.page([Fixture.track("t2", owned: Fixture.owned(.pending))]) {
                $0.offset = 1
                $0.searchID = "s-1"
            },
        ]

        #expect(pages.positions(where: \.isAcquiring) == [1])
        #expect(pages.positions(where: { _ in true }) == [0, 1])
    }
}
