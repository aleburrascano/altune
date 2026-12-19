import AltuneSearch
import Testing

@Suite("The load more button says what it will do")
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
}
