import AltuneSearch
import Foundation
import Testing

@Suite(
    "An unreleased search is trimmed and capped, and its empty list says why",
    .timeLimit(.minutes(1)))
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

        #expect(query.count == min(trimmed.count, 200))
        #expect(trimmed.starts(with: query))
    }

    @Test(
        "an empty list says the artist has none, or names the text that matched nothing",
        arguments: [
            ("", "No playable songs for this artist."),
            ("b", "No matches for \u{201C}b\u{201D}."),
        ])
    func emptyText(query: String, text: String) {
        #expect(UnreleasedQuery.emptyText(for: query) == text)
    }

    @Test("the artist rail holds all of 20 songs, and the first 20 of 21", arguments: [20, 21])
    func railEdges(count: Int) {
        let songs = (1...count).map {
            UnreleasedHit(identityKey: IdentityKey("u\($0)"), title: "U\($0)")
        }

        let rail = UnreleasedQuery.rail(songs)

        #expect(rail.map(\.title) == (1...20).map { "U\($0)" })
    }

    @Test(
        "any artist rail holds the first 20 songs at most",
        arguments: Seeded.numbers(seed: 4481, count: 30, in: 0...60)
    )
    func railProperties(count: Int) {
        let songs = (0..<count).map {
            UnreleasedHit(identityKey: IdentityKey("u\($0)"), title: "U\($0)")
        }

        #expect(UnreleasedQuery.rail(songs) == Array(songs.prefix(20)))
    }

    @Test("the list says loading only for a new query or a person's ask")
    func showsLoading() {
        #expect(
            UnreleasedQuery.showsLoading(
                isAsking: true, shownQuery: "", query: "b", askedByPerson: false))
        #expect(
            UnreleasedQuery.showsLoading(
                isAsking: true, shownQuery: "", query: "", askedByPerson: true))
        #expect(
            !UnreleasedQuery.showsLoading(
                isAsking: true, shownQuery: "", query: "", askedByPerson: false))
        #expect(
            !UnreleasedQuery.showsLoading(
                isAsking: false, shownQuery: nil, query: "", askedByPerson: true))
    }

    @Test(
        "an unreleased list waits for its artist, reads first when it has no list, and goes on when it has one"
    )
    func loadSteps() {
        let waits = UnreleasedLoad(hasArtist: false, hasList: false)
        let first = UnreleasedLoad(hasArtist: true, hasList: false)
        let again = UnreleasedLoad(hasArtist: true, hasList: true)

        #expect(!waits.readsFirst && !waits.goesOn)
        #expect(first.readsFirst && !first.goesOn)
        #expect(!again.readsFirst && again.goesOn)
        #expect(UnreleasedLoad(hasArtist: false, hasList: true) == waits)
    }

    @Test("a list's text is other than the asked text only when it differs")
    func otherText() {
        #expect(UnreleasedQuery.isOther(nil, than: ""))
        #expect(UnreleasedQuery.isOther("a", than: "b"))
        #expect(!UnreleasedQuery.isOther("a", than: "a"))
    }

    @Test("the unreleased list reads again only for new text, and commits only with an artist")
    func unreleasedReadsAndCommits() {
        #expect(UnreleasedQuery.needsRead(isReading: false, shown: "a", query: "b"))
        #expect(!UnreleasedQuery.needsRead(isReading: true, shown: "a", query: "b"))
        #expect(!UnreleasedQuery.needsRead(isReading: false, shown: "b", query: "b"))
        #expect(UnreleasedQuery.commits("b", over: "a", hasArtist: true))
        #expect(!UnreleasedQuery.commits("b", over: "a", hasArtist: false))
        #expect(!UnreleasedQuery.commits("a", over: "a", hasArtist: true))
    }
}
