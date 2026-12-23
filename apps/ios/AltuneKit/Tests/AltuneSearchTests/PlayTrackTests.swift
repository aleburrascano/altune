import AltuneSearch
import Testing

@Suite("A track played from search keeps the search it was found in", .timeLimit(.minutes(1)))
struct PlayTrackTests {
    private func track(searchID: SearchID?) -> PlayTrack {
        PlayTrack(trackID: "u1", title: "Song") {
            $0.artist = "Daft Punk"
            $0.durationSeconds = 65
            $0.searchID = searchID
        }
    }

    @Test("a track takes the search it was found in, and keeps its own when there is none")
    func foundIn() {
        #expect(track(searchID: "own").found(in: "page").searchID == "page")
        #expect(track(searchID: "own").found(in: nil).searchID == "own")
        #expect(track(searchID: nil).found(in: "page").searchID == "page")
    }
}
