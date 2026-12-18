import AltuneSearch
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct UnreleasedQueryTests {
    @Test(
        "any query is trimmed, no longer than the cap and a prefix of the trimmed text",
        arguments: Seeded.queries(seed: 2000, count: 120)
    )
    func normalizedProperties(raw: String) {
        let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines)

        let query = UnreleasedQuery.normalized(raw)

        #expect(query.count <= UnreleasedQuery.maximumLength)
        #expect(trimmed.hasPrefix(query))
        #expect(query.first?.isWhitespace != true)
        #expect(query.count == min(trimmed.count, UnreleasedQuery.maximumLength))
    }
}
