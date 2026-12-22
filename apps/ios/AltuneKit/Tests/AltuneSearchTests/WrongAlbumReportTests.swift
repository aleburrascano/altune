import AltuneSearch
import Foundation
import Testing

@Suite("A wrong album report names the hit's first source", .timeLimit(.minutes(1)))
struct WrongAlbumReportTests {
    @Test("a report takes the kind, the first source and the signature of the hit")
    func fromHit() {
        let hit = Fixture.track("t1")
        let report = WrongAlbumReport(eventID: "e", occurredAt: Date(), hit: hit)

        #expect(report.kind == .track)
        #expect(report.provider == Fixture.provider)
        #expect(report.externalID == ExternalID("t1"))
        #expect(report.resultSignature == hit.resultSignature)
    }
}
