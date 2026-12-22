import AltuneSearch
import Testing

@Suite(
    "The search screen shows suggestions first, then results, then recent searches",
    .timeLimit(.minutes(1)))
struct DiscoverPaneTests {
    @Test(
        "suggestions win over results, and results over recent searches",
        arguments: [
            (true, true, DiscoverPane.suggestions), (true, false, .suggestions),
            (false, true, .results), (false, false, .recent),
        ])
    func pane(hasSuggestions: Bool, hasResults: Bool, pane: DiscoverPane) {
        #expect(DiscoverPane(hasSuggestions: hasSuggestions, hasResults: hasResults) == pane)
    }

    @Test("found suggestions count as suggestions, and none do not")
    func paneFromSuggestions() {
        #expect(
            DiscoverPane(suggestions: [Suggestion(text: "daft", kind: .artist)], hasResults: true)
                == .suggestions)
        #expect(DiscoverPane(suggestions: [], hasResults: true) == .results)
    }
}
