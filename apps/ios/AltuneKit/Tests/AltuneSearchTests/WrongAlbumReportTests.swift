import AltuneSearch
import Foundation
import Testing

@Suite("A wrong album report names the hit's first source", .timeLimit(.minutes(1)))
struct WrongAlbumReportTests {
    @Test("a report takes the kind, the first source and the signature of the hit")
    func fromHit() {
        let hit = Hit(kind: .track, title: "Song t1") {
            $0.sources = [Fixture.source("t1"), Fixture.source("t2")]
            $0.resultSignature = "sig-1"
        }
        let report = WrongAlbumReport(eventID: "e", occurredAt: Date(), hit: hit)

        #expect(report.kind == .track)
        #expect(report.provider == "deezer")
        #expect(report.externalID == ExternalID("t1"))
        #expect(report.resultSignature == "sig-1")
    }
}
