import AltuneSearch
import Testing

@Suite(
    "Suggestions show for the newest read of new typed text, and are announced",
    .timeLimit(.minutes(1)))
struct SuggestionsShownTests {
    @Test("suggestions show for typed text that is not the committed search")
    func suggestions() {
        let found = [Suggestion(text: "daft punk", kind: .artist)]

        #expect(SearchQuery.suggestions(found, typed: "daf", committed: "") == found)
        #expect(SearchQuery.suggestions(found, typed: "daf", committed: "daf").isEmpty)
        #expect(SearchQuery.suggestions(found, typed: "d", committed: "").isEmpty)
    }

    @Test("suggestions show only for the newest read of the typed text, unless cancelled")
    func suggestionsShown() {
        var tickets = NewestReadTickets()
        let older = tickets.issue(for: "a")
        let newest = tickets.issue(for: "a")

        #expect(tickets.shows(newest, query: "a", isCancelled: false))
        #expect(!tickets.shows(newest, query: "a", isCancelled: true))
        #expect(!tickets.shows(older, query: "a", isCancelled: false))
        #expect(!tickets.shows(newest, query: "b", isCancelled: false))
    }

    @Test("found suggestions are announced, and none are not")
    func suggestionsAnnounced() {
        #expect(SearchQuery.announces([Suggestion(text: "daft punk", kind: .artist)]))
        #expect(!SearchQuery.announces([]))
    }
}
