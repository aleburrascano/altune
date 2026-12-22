import AltuneSearch
import Foundation
import Testing

@Suite("Results come in pages of 20, up to 25 pages and offset 200", .timeLimit(.minutes(1)))
struct PagingTests {
    @Test("the next page continues from the last one")
    func nextPage() {
        let first = Fixture.page(
            [Fixture.track("t1"), Fixture.track("t2")], hasMore: true, searchID: "s")
        let second = Fixture.page([Fixture.track("t3")], offset: 2, hasMore: true, searchID: "s")

        #expect(NextPage.after([first])?.offset == 2)
        #expect(NextPage.after([first, second])?.offset == 3)
        #expect(NextPage.after([first])?.searchID == "s")
    }

    @Test("there is no next page after the last, after an empty one, or past the server's limit")
    func noNextPage() {
        let last = Fixture.page([Fixture.track("t1")], hasMore: false)
        let empty = Fixture.page([], hasMore: true)
        let far = Fixture.page(
            [Fixture.track("t1")], offset: NextPage.maximumOffset, hasMore: true)

        #expect(NextPage.after([]) == nil)
        #expect(NextPage.after([last]) == nil)
        #expect(NextPage.after([empty]) == nil)
        #expect(NextPage.after([far]) == nil)
    }

    @Test("pages stop at 25")
    func pageCap() {
        let pages = (0..<NextPage.maximumPages).map {
            Fixture.page([Fixture.track("t\($0)")], offset: $0, hasMore: true)
        }

        #expect(NextPage.after(pages) == nil)
        #expect(NextPage.after(Array(pages.dropLast())) != nil)
    }

    @Test(
        "a next page may start at offset 200 but not past it",
        arguments: [
            (lastOffset: 199, next: 200 as Int?),
            (lastOffset: 200, next: nil),
        ]
    )
    func nextPageOffsetEdge(lastOffset: Int, next: Int?) {
        let page = Fixture.page([Fixture.track("t1")], offset: lastOffset, hasMore: true)

        #expect(NextPage.after([page])?.offset == next)
    }

    @Test(
        "following next pages never skips or repeats a result and stops by the caps",
        arguments: Seeded.numbers(seed: 25, count: 40, in: 0...600)
    )
    func nextPageProperties(total: Int) {
        var pages: [SearchPage] = []
        var request = NextPage.firstRequest(query: "daft")
        for _ in 0...NextPage.maximumPages {
            let count = max(0, min(request.limit, total - request.offset))
            let results = (0..<count).map { Fixture.track("t\(request.offset + $0)") }
            pages.append(
                Fixture.page(
                    results, offset: request.offset, hasMore: request.offset + count < total))
            guard let next = NextPage.after(pages) else { break }
            request = next.request(query: "daft")
        }

        let offsets = pages.map(\.offset)
        let nextAfterLast = NextPage.after(pages)
        let pageCount = pages.count
        let resultCount = pages.allResults.count
        #expect(nextAfterLast == nil)
        #expect(offsets == offsets.indices.map { $0 * NextPage.pageSize })
        #expect(pageCount <= NextPage.maximumPages)
        #expect((offsets.last ?? 0) <= NextPage.maximumOffset)
        #expect(resultCount == min(total, NextPage.maximumOffset + NextPage.pageSize))
    }

    @Test(
        "pages read again replace the old ones and keep those loaded meanwhile, unless fewer came back"
    )
    func refreshed() {
        let old = [
            Fixture.page([Fixture.track("t1")]), Fixture.page([Fixture.track("t2")], offset: 1),
        ]
        let meanwhile = old + [Fixture.page([Fixture.track("t3")], offset: 2)]
        let fresh = [
            Fixture.page([Fixture.track("n1")]), Fixture.page([Fixture.track("n2")], offset: 1),
        ]

        #expect(meanwhile.refreshed(with: fresh, asked: 2) == fresh + [meanwhile[2]])
        #expect(meanwhile.refreshed(with: [fresh[0]], asked: 2) == [fresh[0]])
    }

    @Test("load more reads only when no page is loading and there is a next page")
    func loadMoreReads() {
        let more = [Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1")]
        let last = [Fixture.page([Fixture.track("t1")], hasMore: false, searchID: "s-1")]

        #expect(MorePages.idle.canLoad(after: more))
        #expect(!MorePages.loading.canLoad(after: more))
        #expect(!MorePages.idle.canLoad(after: last))
    }

    @Test("a next page goes after the pages already loaded")
    func pageAdded() {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true, searchID: "s-1")
        let second = Fixture.page([Fixture.track("t2")], offset: 1, searchID: "s-1")

        #expect([first].adding(second) == [first, second])
    }
}
