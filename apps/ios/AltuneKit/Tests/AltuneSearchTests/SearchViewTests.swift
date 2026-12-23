import AltuneSearch
import Foundation
import Testing

@Suite("A search shows what state it is in", .timeLimit(.minutes(1)))
struct SearchViewTests {
    @Test("a search is loading, failed, empty or showing results")
    func searchView() {
        let results = Fixture.page([Fixture.track("t1")])
        let none = Fixture.page([])

        #expect(SearchView(pages: .loading) == .loading)
        #expect(
            SearchView(pages: .failed(.offline))
                == .error("Couldn't search. You seem to be offline. Try again."))
        #expect(SearchView(pages: .loaded([none])) == .empty)
        #expect(SearchView(pages: .loaded([none, results])) == .results)
    }

    @Test("a correction needs both the corrected and the original query")
    func correction() {
        #expect(Correction(page: nil) == nil)
        #expect(
            Correction(
                page: SearchPage(query: "a") { $0.correctedQuery = "x" }) == nil)
        let corrected = SearchPage(query: "a") {
            $0.correctedQuery = "x"
            $0.originalQuery = "y"
        }
        let correction = Correction(page: corrected)
        #expect(correction?.corrected == "x")
        #expect(correction?.original == "y")
    }
}
