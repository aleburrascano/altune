import AltuneSearch
import Foundation
import Testing

@Suite("Results come in pages of 20, up to 25 pages and offset 200", .timeLimit(.minutes(1)))
struct PagingTests {
    @Test("the next page continues from the last one")
    func nextPage() {
        let first = Fixture.page([Fixture.track("t1"), Fixture.track("t2")]) {
            $0.hasMore = true
            $0.searchID = "s"
        }
        let second = Fixture.page([Fixture.track("t3")]) {
            $0.offset = 2
            $0.hasMore = true
            $0.searchID = "s"
        }

        #expect(NextPage.after([first])?.offset == 2)
        #expect(NextPage.after([first, second])?.offset == 3)
        #expect(NextPage.after([first])?.searchID == "s")
    }

    @Test("there is no next page after the last or after an empty one")
    func noNextPage() {
        let last = Fixture.page([Fixture.track("t1")]) { $0.hasMore = false }
        let empty = Fixture.page([]) { $0.hasMore = true }

        #expect(NextPage.after([]) == nil)
        #expect(NextPage.after([last]) == nil)
        #expect(NextPage.after([empty]) == nil)
    }

    @Test("pages stop at 25")
    func pageCap() {
        let pages = (0..<25).map { index in
            Fixture.page([Fixture.track("t\(index)")]) {
                $0.offset = index
                $0.hasMore = true
            }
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
        let page = Fixture.page([Fixture.track("t1")]) {
            $0.offset = lastOffset
            $0.hasMore = true
        }

        #expect(NextPage.after([page])?.offset == next)
    }

    @Test(
        "following next pages never skips or repeats a result and stops by the caps",
        arguments: Seeded.numbers(seed: 25, count: 40, in: 0...600)
    )
    func nextPageProperties(total: Int) {
        var pages: [SearchPage] = []
        var offsets: [Int] = []
        var request = NextPage.firstRequest(query: "daft")
        for _ in 0...25 {
            offsets.append(request.offset)
            let count = max(0, min(request.limit, total - request.offset))
            let results = (0..<count).map { Fixture.track("t\(request.offset + $0)") }
            pages.append(
                Fixture.page(results) {
                    $0.offset = request.offset
                    $0.hasMore = request.offset + count < total
                })
            guard let next = NextPage.after(pages) else { break }
            request = next.request(query: "daft")
        }

        let nextAfterLast = NextPage.after(pages)
        let pageCount = pages.count
        let resultCount = pages.allResults.count
        #expect(nextAfterLast == nil)
        #expect(offsets == offsets.indices.map { $0 * 20 })
        #expect(pageCount <= 25)
        #expect((offsets.last ?? 0) <= 200)
        #expect(resultCount == min(total, 220))
    }

    @Test("load more reads only when no page is loading and there is a next page")
    func loadMoreReads() {
        let more = [
            Fixture.page([Fixture.track("t1")]) {
                $0.hasMore = true
                $0.searchID = "s-1"
            }
        ]
        let last = [
            Fixture.page([Fixture.track("t1")]) {
                $0.hasMore = false
                $0.searchID = "s-1"
            }
        ]

        #expect(MorePages.idle.canLoad(after: more))
        #expect(!MorePages.loading.canLoad(after: more))
        #expect(!MorePages.idle.canLoad(after: last))
    }
}
