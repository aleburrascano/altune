import AltuneSearch
import Foundation
import Testing

@Suite("A search shows what state it is in", .timeLimit(.minutes(1)))
struct SearchViewTests {
    @Test("a search is idle under two characters, then loading, failed, empty or showing results")
    func searchView() {
        let results = Fixture.page([Fixture.track("t1")])
        let none = Fixture.page([])

        #expect(SearchView(query: "d", pages: .loading) == .idle)
        #expect(SearchView(query: "da", pages: .loading) == .loading)
        #expect(
            SearchView(query: "da", pages: .failed(.offline))
                == .error("Couldn't search. You seem to be offline. Try again."))
        #expect(SearchView(query: "da", pages: .loaded([none])) == .empty)
        #expect(SearchView(query: "da", pages: .loaded([none, results])) == .results)
    }

    @Test("a correction needs both the corrected and the original query")
    func correction() {
        #expect(Correction(page: nil) == nil)
        #expect(Correction(page: SearchPage(query: "a", correctedQuery: "x")) == nil)
        #expect(
            Correction(page: SearchPage(query: "a", correctedQuery: "", originalQuery: "y")) == nil)
        #expect(
            Correction(page: SearchPage(query: "a", correctedQuery: "x", originalQuery: "")) == nil)
        let corrected = SearchPage(query: "a", correctedQuery: "x", originalQuery: "y")
        let correction = Correction(page: corrected)
        #expect(correction?.corrected == "x")
        #expect(correction?.original == "y")
    }
}
