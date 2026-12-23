import AltuneSearch
import Foundation
import Testing

@Suite("A section offers see all and the results offer their chips", .timeLimit(.minutes(1)))
struct ResultsFilterTests {
    private static func tracks(_ count: Int) -> [Hit] {
        (0..<count).map { Fixture.track("t\($0)") }
    }

    private static func songs(_ count: Int) -> [UnreleasedHit] {
        (0..<count).map { UnreleasedHit(identityKey: IdentityKey("u\($0)"), title: "U\($0)") }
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
        "any section previews its first five items at most, and offers see all only past five",
        arguments: Seeded.numbers(seed: 5, count: 40, in: 0...30)
    )
    func sectionPreviewProperties(count: Int) {
        let items = Self.tracks(count)

        let section = HitSection(kind: .track, hasMore: false, items: items)

        #expect(section.previewItems == Array(items.prefix(5)))
        #expect((section.seeAllFilter == .track) == (count > 5))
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

    @Test(
        "any unreleased list previews its first three songs at most, and has more only past three",
        arguments: Seeded.numbers(seed: 3, count: 40, in: 0...12)
    )
    func unreleasedPreviewProperties(count: Int) {
        let songs = Self.songs(count)

        let preview = ResultsFilter.unreleasedPreview(of: songs)

        #expect(preview == Array(songs.prefix(3)))
        #expect(ResultsFilter.hasMoreUnreleased(than: songs) == (count > 3))
    }
}
