import AltuneSearch
import Foundation
import Testing

@Suite("A search shows what state it is in", .timeLimit(.minutes(1)))
struct SearchViewTests {
    @Test("a find is loading, failed, empty or showing results")
    func searchView() {
        let results = Fixture.page([Fixture.track("t1")])
        let none = Fixture.page([])

        #expect(SearchView(page: .loading) == .loading)
        #expect(
            SearchView(page: .failed(.offline))
                == .error("Couldn't search. You seem to be offline. Try again."))
        #expect(SearchView(page: .loaded(none)) == .empty)
        #expect(SearchView(page: .loaded(results)) == .results)
    }
}
