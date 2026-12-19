import AltuneSearch
import Testing

@Suite("A result is saved as a new track with what the server gave", .timeLimit(.minutes(1)))
struct NewTrackTests {
    @Test("a new track from a hit keeps every field the server gave and caps the sources")
    func newTrack() {
        let sources = (1...20).map { HitSource(provider: "deezer", externalID: "id\($0)") }
        let hit = Hit(
            kind: .track, title: "One More Time", subtitle: "Daft Punk",
            sources: [HitSource(provider: "itunes", externalID: "")] + sources,
            year: 2000, durationSeconds: 320, explicit: false, album: "Discovery", isrc: "FR1",
            genre: "House", mbid: "mb", trackNumber: 1, featuredArtists: ["Romanthony"])

        let track = NewTrack(hit: hit)

        #expect(track.title == "One More Time")
        #expect(track.artist == "Daft Punk")
        #expect(track.album == "Discovery")
        #expect(track.durationSeconds == 320)
        #expect(track.featuredArtists == ["Romanthony"])
        #expect(track.sources == Array(sources.prefix(16)))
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

        let track = NewTrack(hit: Hit(kind: .track, title: "x", sources: sources))

        #expect(track.sources == Array(sources.prefix(kept)))
    }

    @Test(
        "a new track keeps only the sources with an id, at most 16, in the hit's order",
        arguments: Seeded.sourceMixes(seed: 4481, count: 80)
    )
    func sourceProperties(mix: SourceMix) {
        let sources = mix.hasID.enumerated().map {
            HitSource(provider: "deezer", externalID: $0.element ? "id\($0.offset)" : "")
        }
        let withID = sources.filter { !$0.externalID.value.isEmpty }

        let kept = NewTrack(hit: Hit(kind: .track, title: "x", sources: sources)).sources

        #expect(kept.allSatisfy { !$0.externalID.value.isEmpty })
        #expect(kept.count == min(withID.count, NewTrack.maximumSources))
        #expect(kept == Array(withID.prefix(kept.count)))
    }

    @Test("a new track is reported about by its first source")
    func about() {
        let track = NewTrack(hit: Fixture.track("t1"))

        #expect(track.about == Fixture.source("t1").reference)
    }
}
