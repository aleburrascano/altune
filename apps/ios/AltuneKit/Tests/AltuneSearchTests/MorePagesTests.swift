import AltuneSearch
import Testing

@Suite("The load more button says what it will do", .timeLimit(.minutes(1)))
struct MorePagesTests {
    @Test(
        "load more says load more, loading or retry",
        arguments: [
            (MorePages.idle, "Load more"), (.loading, "Loading more…"),
            (.failed("Couldn't load more."), "Try loading more again"),
        ])
    func title(pages: MorePages, title: String) {
        #expect(pages.title == title)
    }

    @Test("a failed page says why, and load more waits while a page loads")
    func failureAndCanLoad() {
        #expect(MorePages.failed("Couldn't load more.").failure == "Couldn't load more.")
        #expect(MorePages.idle.failure == nil)
        #expect(MorePages.idle.canLoad)
        #expect(!MorePages.loading.canLoad)
    }

    @Test("the load more button shows while a next page exists or a page is loading or failed")
    func showsButton() {
        #expect(MorePages.idle.showsButton(hasMorePages: true))
        #expect(!MorePages.idle.showsButton(hasMorePages: false))
        #expect(MorePages.loading.showsButton(hasMorePages: false))
        #expect(MorePages.failed("x").showsButton(hasMorePages: false))
    }

    @Test("the last library row asks for the next page while no page loads or failed")
    func lastRowAsks() {
        #expect(MorePages.idle.asksNextPage(when: "u2", appearsIn: Self.twoRows))
    }

    @Test(
        "a row that is not last, or a last row while a page loads or failed, asks for nothing",
        arguments: [
            (MorePages.idle, "u1"), (.loading, "u2"), (.failed("Couldn't load more."), "u2"),
        ] as [(MorePages, TrackID)])
    func otherRowsAskNothing(pages: MorePages, row: TrackID) {
        #expect(!pages.asksNextPage(when: row, appearsIn: Self.twoRows))
        #expect(!pages.asksNextPage(when: row, appearsIn: nil))
    }

    private static let twoRows = LibraryTrackPage(
        items: ["u1", "u2"].map {
            LibraryTrack(
                id: TrackID($0), title: "Song", artist: "Daft Punk", album: nil,
                durationSeconds: nil, status: .ready)
        }, total: 5)
}
