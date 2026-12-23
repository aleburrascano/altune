import AltuneSearch
import AltuneShared
import Testing

@Suite(
    "A library is read a page at a time, up to 2000 rows, by its own key", .timeLimit(.minutes(1)))
struct LibraryTrackTests {
    @Test(
        "a look again rereads as many rows as are shown, at least 100 and at most 2000",
        arguments: [
            (shown: nil, limit: 100), (shown: 40, limit: 100), (shown: 99, limit: 100),
            (shown: 100, limit: 100), (shown: 101, limit: 101), (shown: 150, limit: 150),
            (shown: 2000, limit: 2000), (shown: 2001, limit: 2000), (shown: 2100, limit: 2000),
        ] as [(shown: Int?, limit: Int)]
    )
    func rereadSize(shown: Int?, limit: Int) {
        let page = shown.map { LibraryTrackPage(items: Self.tracks($0), total: 5000) }

        #expect(LibraryPageRequest.rereading(page) == LibraryPageRequest(offset: 0, limit: limit))
    }

    @Test(
        "the next page asks for 100 rows, then only what is left below 2000, and none at 2000",
        arguments: [(1900, 100), (1901, 99), (1999, 1), (2000, nil)] as [(shown: Int, limit: Int?)]
    )
    func nextPageNearTheBound(shown: Int, limit: Int?) {
        let page = LibraryTrackPage(items: Self.tracks(shown), total: 5000)

        #expect(page.nextPage == limit.map { LibraryPageRequest(offset: shown, limit: $0) })
    }

    @Test(
        "next pages from any shown count reach the total or 2000 rows, never more, without a gap",
        arguments: Seeded.numbers(seed: 2000, count: 60, in: 0...6000)
    )
    func pagingProperties(seed: Int) {
        var random = Seeded(seed: UInt64(seed))
        let total = Int.random(in: 0...5000, using: &random)
        let shown = Int.random(in: 0...min(total, 2000), using: &random)
        var page = LibraryTrackPage(items: Self.tracks(shown), total: total)

        let reread = LibraryPageRequest.rereading(page)
        var pagesRead = 0
        while let next = page.nextPage, pagesRead < Self.mostPagesToTheCap {
            pagesRead += 1
            let shownCount = page.items.count
            #expect(next.offset == shownCount)
            #expect(next.limit > 0)
            #expect(next.offset + next.limit <= 2000)
            let count = max(0, min(next.limit, total - next.offset))
            page = page.adding(
                LibraryTrackPage(
                    items: Array(Self.tracks(next.offset + count)[next.offset...]), total: total))
        }

        let shownCount = page.items.count
        let hasMore = page.hasMore
        #expect(reread.offset == 0)
        #expect(reread.limit == min(2000, max(100, shown)))
        #expect(shownCount == min(total, 2000))
        #expect(!hasMore)
    }

    @Test(
        "a next page's total replaces the shown one, so a library that grew or shrank pages by it",
        arguments: [
            NextTotal(first: 200, next: 350, nextPage: LibraryPageRequest(offset: 200, limit: 100)),
            NextTotal(first: 250, next: 200, nextPage: nil),
        ]
    )
    func nextPageTotalWins(_ totals: NextTotal) {
        let first = LibraryTrackPage(items: Self.tracks(100), total: totals.first)
        let second = LibraryTrackPage(
            items: Array(Self.tracks(200)[100...]), total: totals.next)

        let page = first.adding(second)
        let shownCount = page.items.count
        let total = page.total
        let hasMore = page.hasMore
        let nextPage = page.nextPage

        #expect(shownCount == 200)
        #expect(total == totals.next)
        #expect(hasMore == (totals.nextPage != nil))
        #expect(nextPage == totals.nextPage)
    }

    @Test("an album's and an artist's library reads are told apart")
    func work() {
        let album = LibraryFilter.album(identityKey: IdentityKey("al"))
        let artist = LibraryFilter.artist(identityKey: IdentityKey("ar"))

        #expect(album.refreshWork == .refreshAlbumLibrary)
        #expect(artist.refreshWork == .refreshArtistLibrary)
        #expect(album.subject == .identity(IdentityKey("al")))
        #expect(artist.subject == .identity(IdentityKey("ar")))
    }

    private static let mostPagesToTheCap = 21

    private static func tracks(_ count: Int) -> [LibraryTrack] {
        (0..<count).map {
            LibraryTrack(id: "u\($0)", title: "Song") {
                $0.artist = "Daft Punk"
                $0.status = .ready
            }
        }
    }
}

struct NextTotal: Sendable, CustomTestStringConvertible {
    let first: Int
    let next: Int
    let nextPage: LibraryPageRequest?

    var testDescription: String {
        "total \(first) then \(next)"
    }
}
