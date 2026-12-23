import AltuneSearch
import Foundation
import Testing

@Suite("A section offers see all and the results offer their chips", .timeLimit(.minutes(1)))
struct ResultsFilterTests {
    private static func tracks(_ count: Int) -> [Hit] {
        (0..<count).map { Fixture.track("t\($0)") }
    }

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
        "a section previews all of its five items, and the first five of six",
        arguments: [
            (5, ["Song t0", "Song t1", "Song t2", "Song t3", "Song t4"]),
            (6, ["Song t0", "Song t1", "Song t2", "Song t3", "Song t4"]),
        ]
    )
    func sectionPreview(count: Int, shown: [String]) {
        let section = HitSection(kind: .track, hasMore: false, items: Self.tracks(count))

        #expect(section.previewItems.map(\.title) == shown)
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

    @Test("the results preview the first three unreleased songs and say when there are more")
    func unreleasedPreview() {
        let songs = (1...4).map {
            UnreleasedHit(identityKey: IdentityKey("u\($0)"), title: "U\($0)")
        }

        #expect(ResultsFilter.unreleasedPreview(of: songs) == Array(songs.prefix(3)))
        #expect(ResultsFilter.hasMoreUnreleased(than: songs))
        #expect(!ResultsFilter.hasMoreUnreleased(than: Array(songs.prefix(3))))
    }

}
