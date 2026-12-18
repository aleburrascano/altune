import AltuneSearch
import Foundation
import Testing

@Suite("A section offers see all", .timeLimit(.minutes(1)))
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
}
