import AltuneSearch
import Foundation
import Testing

@Suite(
    "A result opens its page by source, kind and a query to find it again", .timeLimit(.minutes(1)))
struct DetailTargetTests {
    @Test("a detail target is the first source with an id and a recovery query of title and artist")
    func detailTarget() {
        let hit = Hit(
            kind: .album, title: "Discovery", subtitle: "Daft Punk",
            sources: [
                HitSource(provider: "deezer", externalID: ""),
                HitSource(provider: "itunes", externalID: "42"),
            ])

        let target = DetailTarget(hit: hit)

        #expect(
            target
                == DetailTarget(
                    kind: .album, source: HitSource(provider: "itunes", externalID: "42"),
                    query: "Discovery Daft Punk"))
    }

    @Test("a hit with no usable source or of no known kind is a plain row")
    func noDetail() {
        #expect(DetailTarget(hit: Hit(kind: .track, title: "x")) == nil)
        #expect(
            DetailTarget(
                hit: Hit(
                    kind: .track, title: "x", sources: [HitSource(provider: "a", externalID: "")]))
                == nil)
        #expect(
            DetailTarget(hit: Hit(kind: .other, title: "x", sources: [Fixture.source("1")])) == nil)
    }

    @Test("the recovery query of a detail page is cut to what the server accepts")
    func recoveryQueryCapped() throws {
        let long = (1...60).map { "w\($0)" }.joined(separator: " ")
        let hit = Hit(kind: .track, title: long, subtitle: "Artist", sources: [Fixture.source("1")])

        let target = try #require(DetailTarget(hit: hit))

        #expect(target.query.split(separator: " ").count == SearchQuery.maximumWords)
        #expect(target.query.unicodeScalars.count <= SearchQuery.maximumCodePoints)
    }
}
