import AltuneSearch
import Testing

@Suite("A library list ends in nothing, loading, or a retry that says why", .timeLimit(.minutes(1)))
struct LibraryListEndTests {
    @Test(
        "no next page asked ends in nothing, one loading says so, and a failed one offers a retry",
        arguments: [
            (MorePages.idle, LibraryListEnd.nothing),
            (.loading, .loading("Loading…")),
            (.failed("Couldn't load more."), .retry("Couldn't load more.")),
        ])
    func end(more: MorePages, end: LibraryListEnd) {
        #expect(LibraryListEnd(more) == end)
    }
}
