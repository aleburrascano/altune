import AltuneSearch
import Testing

@Suite(.timeLimit(.minutes(1)))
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

    @Test("a query keeps its first 32 words and drops the rest")
    func wordCap() {
        let words = (1...40).map { "w\($0)" }

        let committed = SearchQuery.committable(words.joined(separator: " "))

        #expect(committed == words.prefix(32).joined(separator: " "))
    }

    @Test("exactly 32 words are kept whole")
    func wordCapBoundary() {
        let words = (1...32).map { "w\($0)" }

        #expect(
            SearchQuery.committable(words.joined(separator: " ")) == words.joined(separator: " "))
    }

    @Test("a query keeps its first 200 characters")
    func characterCap() {
        let committed = SearchQuery.committable(String(repeating: "a", count: 250))

        #expect(committed == String(repeating: "a", count: 200))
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
}
