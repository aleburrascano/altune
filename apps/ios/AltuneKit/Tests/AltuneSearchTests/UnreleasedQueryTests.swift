import AltuneSearch
import Foundation
import Testing

@Suite("An unreleased search is trimmed and capped", .timeLimit(.minutes(1)))
struct UnreleasedQueryTests {
    @Test(
        "any query is trimmed, no longer than the server's code points and a prefix of the trimmed text",
        arguments: Seeded.queries(seed: 2000, count: 120) + [
            String(repeating: "e\u{301}", count: 150),
            " " + String(repeating: "👩‍👩‍👧", count: 60),
        ]
    )
    func normalizedProperties(raw: String) {
        let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines).unicodeScalars

        let query = UnreleasedQuery.normalized(raw).unicodeScalars

        #expect(query.count == min(trimmed.count, UnreleasedQuery.maximumCodePoints))
        #expect(trimmed.starts(with: query))
    }
}
