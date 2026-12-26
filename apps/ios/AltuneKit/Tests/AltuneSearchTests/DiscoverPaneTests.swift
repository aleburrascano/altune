import AltuneSearch
import Testing

@Suite(
    "The search screen shows results once there are any, else recent searches",
    .timeLimit(.minutes(1)))
struct DiscoverPaneTests {
    @Test(
        "results win over recent searches",
        arguments: [(true, DiscoverPane.results), (false, .recent)])
    func pane(hasResults: Bool, pane: DiscoverPane) {
        #expect(DiscoverPane(hasResults: hasResults) == pane)
    }
}
