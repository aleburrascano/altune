import AltuneSearch
import Foundation
import Testing

@Suite(
    "A result opens its page by source, kind and a query to find it again", .timeLimit(.minutes(1)))
struct DetailTargetTests {
    @Test("a detail target is the first source and a recovery query of title and artist")
    func detailTarget() {
        let hit = Hit(kind: .album, title: "Discovery") {
            $0.subtitle = "Daft Punk"
            $0.sources = [
                HitSource(provider: "itunes", externalID: "42"),
                HitSource(provider: "deezer", externalID: "7"),
            ]
        }

        let target = DetailTarget(hit: hit)

        #expect(
            target
                == DetailTarget(
                    kind: .album, source: HitSource(provider: "itunes", externalID: "42"),
                    query: "Discovery Daft Punk"))
    }

    @Test("a hit with no source or of no known kind is a plain row")
    func noDetail() {
        #expect(DetailTarget(hit: Hit(kind: .track, title: "x")) == nil)
        #expect(
            DetailTarget(
                hit: Hit(kind: .other, title: "x") { $0.sources = [Fixture.source("1")] }) == nil)
    }

    @Test("the recovery query of a detail page is cut to what the server accepts")
    func recoveryQueryCapped() throws {
        let long = (1...60).map { "w\($0)" }.joined(separator: " ")
        let hit = Hit(kind: .track, title: long) {
            $0.subtitle = "Artist"
            $0.sources = [Fixture.source("1")]
        }

        let target = try #require(DetailTarget(hit: hit))

        let capped = (1...32).map { "w\($0)" }.joined(separator: " ")
        #expect(
            target
                == DetailTarget(
                    kind: .track, source: Fixture.source("1"), query: SearchQuery.query(capped)))
    }
}

extension DetailTargetTests {
    @Test("the lookup asks for the target's kind, and an unsearchable target asks nothing")
    func lookup() throws {
        let request = try #require(DetailTarget(hit: Fixture.track("t1"))?.lookupRequest)

        #expect(request.kinds == [.track])
        #expect(request.limit == 20)
        let blank = DetailTarget(kind: .track, source: Fixture.source("t1"), query: nil)
        #expect(blank.lookupRequest == nil)
    }
}
