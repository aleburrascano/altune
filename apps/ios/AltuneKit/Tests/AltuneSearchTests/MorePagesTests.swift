import AltuneSearch
import Testing

@Suite("A library list's next page waits while one loads", .timeLimit(.minutes(1)))
struct MorePagesTests {
    @Test("a failed page says why, and load more waits while a page loads")
    func failureAndCanLoad() {
        #expect(MorePages.failed("Couldn't load more.").failure == "Couldn't load more.")
        #expect(MorePages.idle.failure == nil)
        #expect(MorePages.idle.canLoad)
        #expect(!MorePages.loading.canLoad)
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
            LibraryTrack(id: TrackID($0), title: "Song") {
                $0.artist = "Daft Punk"
                $0.status = .ready
            }
        }, total: 5)
}
