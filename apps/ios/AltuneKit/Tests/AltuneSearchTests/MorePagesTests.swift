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
}
