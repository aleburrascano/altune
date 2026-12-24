import AltuneSearch
import Testing

@Suite("Only recording a search and saving an album's track are writes", .timeLimit(.minutes(1)))
struct SearchWorkTests {
    @Test(
        "recording a search and saving a track of an album are writes, reads are not",
        arguments: [
            (SearchWork.recordSearch, true), (.saveAllTrack, true), (.refreshResults, false),
            (.readHistory, false), (.refreshArtistUnreleased, false),
        ])
    func isWrite(work: SearchWork, isWrite: Bool) {
        #expect(work.isWrite == isWrite)
    }
}
