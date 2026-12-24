import AltuneSearch
import Foundation
import Testing

@Suite("A query is trimmed and capped as the server takes it", .timeLimit(.minutes(1)))
struct SearchQueryTests {
    @Test(
        "a query is searchable from two characters, spaces not counted",
        arguments: [
            (text: "", searchable: false),
            (text: "a", searchable: false),
            (text: " a ", searchable: false),
            (text: "   ", searchable: false),
            (text: "ab", searchable: true),
            (text: "  ab  ", searchable: true),
            (text: "日本", searchable: true),
        ]
    )
    func minimumLength(text: String, searchable: Bool) {
        #expect(SearchQuery.isSearchable(text) == searchable)
    }

    @Test(
        "a committed query has its spaces collapsed and trimmed",
        arguments: [
            (raw: "  daft   punk ", committed: "daft punk"),
            (raw: "daft\tpunk\n", committed: "daft punk"),
            (raw: "", committed: ""),
            (raw: "   ", committed: ""),
        ]
    )
    func collapsesSpaces(raw: String, committed: String) {
        #expect(SearchQuery.committable(raw) == committed)
    }

    @Test("exactly 32 words are kept whole")
    func wordCapBoundary() {
        let words = (1...32).map { "w\($0)" }

        #expect(
            SearchQuery.committable(words.joined(separator: " ")) == words.joined(separator: " "))
    }

    @Test("a character cap counts code points, so an emoji is never cut in two")
    func characterCapCountsCodePoints() {
        let committed = SearchQuery.committable(String(repeating: "😀", count: 250))

        #expect(committed == String(repeating: "😀", count: 200))
    }

    @Test("a cap that falls on a space leaves no trailing space")
    func capThenTrim() {
        let raw = String(repeating: "a", count: 199) + " bbb"

        #expect(SearchQuery.committable(raw) == String(repeating: "a", count: 199))
    }

    @Test("the 33rd word is the first one dropped")
    func wordCapEdge() {
        let words = (1...33).map { "w\($0)" }

        let committed = SearchQuery.committable(words.joined(separator: " "))

        #expect(committed == words.prefix(32).joined(separator: " "))
    }

    @Test(
        "200 code points are kept whole and the 201st is cut",
        arguments: [
            (count: 199, kept: 199),
            (count: 200, kept: 200),
            (count: 201, kept: 200),
        ]
    )
    func characterCapEdge(count: Int, kept: Int) {
        let committed = SearchQuery.committable(String(repeating: "é", count: count))

        #expect(committed == String(repeating: "é", count: kept))
    }

    @Test(
        "any committed query is short, single spaced, trimmed and unchanged when committed again",
        arguments: Seeded.queries(seed: 4481, count: 120)
    )
    func committedQueryProperties(raw: String) {
        let committed = SearchQuery.committable(raw)
        let words = committed.split(separator: " ")
        let collapsed = raw.split(whereSeparator: \.isWhitespace).joined(separator: " ")

        #expect(committed.unicodeScalars.count <= 200)
        #expect(words.count <= 32)
        #expect(!committed.contains("  "))
        #expect(committed.trimmingCharacters(in: .whitespacesAndNewlines) == committed)
        #expect(!committed.contains { $0.isWhitespace && $0 != " " })
        #expect(SearchQuery.committable(committed) == committed)
        #expect(collapsed.hasPrefix(committed))
    }

    @Test("a short typed text gets a hint, an empty or searchable one none")
    func hint() {
        #expect(SearchQuery.hint(for: "d") == "Type at least 2 characters to search.")
        #expect(SearchQuery.hint(for: "") == nil)
        #expect(SearchQuery.hint(for: "da") == nil)
    }

    @Test("suggestions show for searchable text not yet committed")
    func showsSuggestions() {
        #expect(SearchQuery.showsSuggestions(typed: "daft", committed: ""))
        #expect(!SearchQuery.showsSuggestions(typed: "daft", committed: "daft"))
        #expect(!SearchQuery.showsSuggestions(typed: "d", committed: ""))
    }

    @Test("typed text is committed when it changed and is empty or searchable")
    func commits() {
        #expect(SearchQuery.commits(typed: "daft", after: ""))
        #expect(SearchQuery.commits(typed: "", after: "daft"))
        #expect(!SearchQuery.commits(typed: "daft", after: "daft"))
        #expect(!SearchQuery.commits(typed: "d", after: ""))
    }

    @Test("only text that is not empty counts as a typed search")
    func typedSearch() {
        #expect(SearchQuery.countsAsTyped("daft"))
        #expect(!SearchQuery.countsAsTyped(""))
    }
}
