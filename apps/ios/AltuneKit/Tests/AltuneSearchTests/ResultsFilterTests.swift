import AltuneSearch
import Foundation
import Testing

@Suite("A section offers see all and the results offer their chips", .timeLimit(.minutes(1)))
struct ResultsFilterTests {
    @Test("a section offers see all when it has more or more than five")
    func seeAll() {
        let five = HitSection(
            kind: .track, hasMore: false, items: (1...5).map { Fixture.track("\($0)") })
        let six = HitSection(
            kind: .track, hasMore: false, items: (1...6).map { Fixture.track("\($0)") })
        let more = HitSection(kind: .album, hasMore: true, items: [Fixture.album("a1")])
        let other = HitSection(kind: .other, hasMore: true, items: [Hit(kind: .other, title: "x")])

        #expect(five.seeAllFilter == nil)
        #expect(six.seeAllFilter == .track)
        #expect(more.seeAllFilter == .album)
        #expect(other.seeAllFilter == nil)
    }

    @Test(
        "the chips add unreleased when there are unreleased songs or the filter is on them",
        arguments: [
            (false, ResultsFilter.all, [ResultsFilter.all, .album, .track, .artist]),
            (true, .all, [.all, .album, .track, .artist, .unreleased]),
            (false, .unreleased, [.all, .album, .track, .artist, .unreleased]),
        ])
    func chips(hasUnreleased: Bool, selected: ResultsFilter, chips: [ResultsFilter]) {
        #expect(ResultsFilter.chips(hasUnreleased: hasUnreleased, selected: selected) == chips)
    }
}
