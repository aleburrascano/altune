import AltuneSearch
import Foundation
import Testing

@Suite("A result is saved as a new track with what the server gave", .timeLimit(.minutes(1)))
struct NewTrackTests {
    @Test("a new track from a hit keeps every field the server gave")
    func newTrack() {
        let source = HitSource(provider: "deezer", externalID: "id1")
        let hit = Hit(kind: .track, title: "One More Time") {
            $0.subtitle = "Daft Punk"
            $0.imageURL = URL(string: "https://img.altune.test/omt.jpg")
            $0.sources = [source]
            $0.year = 2000
            $0.durationSeconds = 320
            $0.explicit = false
            $0.album = "Discovery"
            $0.isrc = "FR1"
            $0.genre = "House"
            $0.mbid = "mb"
            $0.trackNumber = 1
            $0.featuredArtists = ["Romanthony"]
        }

        let track = NewTrack(hit: hit)

        #expect(track.title == "One More Time")
        #expect(track.artist == "Daft Punk")
        #expect(track.album == "Discovery")
        #expect(track.artworkURL == URL(string: "https://img.altune.test/omt.jpg"))
        #expect(track.durationSeconds == 320)
        #expect(track.isrc == "FR1")
        #expect(track.genre == "House")
        #expect(track.year == 2000)
        #expect(track.trackNumber == 1)
        #expect(track.mbid == "mb")
        #expect(track.explicit == false)
        #expect(track.featuredArtists == ["Romanthony"])
        #expect(track.sources == [source])
    }

    @Test("a hit without an artist is saved with an empty artist, never nil")
    func newTrackWithoutArtist() {
        #expect(NewTrack(hit: Hit(kind: .track, title: "x")).artist == "")
    }

    @Test(
        "a new track keeps 16 sources whole and drops the 17th",
        arguments: [(sent: 15, kept: 15), (sent: 16, kept: 16), (sent: 17, kept: 16)]
    )
    func newTrackSourceEdge(sent: Int, kept: Int) {
        let sources = (1...sent).map { HitSource(provider: "deezer", externalID: "id\($0)") }

        let track = NewTrack(
            hit: Hit(kind: .track, title: "x") { $0.sources = sources })

        #expect(track.sources == Array(sources.prefix(kept)))
    }

    @Test(
        "any new track keeps the hit's first 16 sources at most",
        arguments: Seeded.numbers(seed: 16, count: 40, in: 0...40)
    )
    func newTrackSourceProperties(count: Int) {
        let sources = (0..<count).map { HitSource(provider: "deezer", externalID: "id\($0)") }

        let track = NewTrack(hit: Hit(kind: .track, title: "x") { $0.sources = sources })

        #expect(track.sources == Array(sources.prefix(16)))
    }

    @Test("a new track is reported about by its first source")
    func about() {
        let track = NewTrack(hit: Fixture.track("t1"))

        #expect(track.about?.text == "deezer:t1")
    }
}
