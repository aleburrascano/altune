import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite(
    "A filter picks its kind's rows, says when it has none, and offers unreleased when found",
    .timeLimit(.minutes(1)))
struct ResultsFilterRulesTests {
    private let hits = [Fixture.track("t1"), Fixture.album("a1"), Fixture.track("t2")]

    @Test("a kind filter keeps its kind's rows, and all keeps none for the filtered list")
    func filtered() {
        #expect(ResultsFilter.track.hits(from: hits) == [Fixture.track("t1"), Fixture.track("t2")])
        #expect(ResultsFilter.all.hits(from: hits).isEmpty)
    }

    @Test("an empty filtered list says none were found for its kind")
    func noneFound() {
        #expect(ResultsFilter.artist.noneFoundText(for: []) == Strings.Search.Results.Artists.empty)
        #expect(ResultsFilter.track.noneFoundText(for: hits) == nil)
        #expect(ResultsFilter.all.noneFoundText(for: []) == nil)
    }

    @Test("the unreleased chip shows when unreleased songs were found")
    func unreleasedChip() {
        let found = [UnreleasedHit(identityKey: IdentityKey("u"), title: "Leak")]

        #expect(ResultsFilter.chips(unreleased: found, selected: .all).contains(.unreleased))
        #expect(!ResultsFilter.chips(unreleased: [], selected: .all).contains(.unreleased))
        #expect(!ResultsFilter.chips(unreleased: nil, selected: .all).contains(.unreleased))
    }
}
