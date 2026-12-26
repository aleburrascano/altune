import AltuneSearch
import Testing

@Suite("A song page's facts are the found song's own", .timeLimit(.minutes(1)))
struct SongFactsTests {
    @Test("a found song shows its album, year and length, and no guests it does not carry")
    func foundSong() {
        let song = Hit(kind: .track, title: "Bohemian Rhapsody") {
            $0.subtitle = "Queen"
            $0.album = "A Night at the Opera"
            $0.year = 1975
            $0.durationSeconds = 354
        }

        let facts = song.facts.map { "\($0.label): \($0.value)" }

        #expect(facts == ["Album: A Night at the Opera", "Year: 1975", "Length: 5:54"])
        #expect(song.line == "Song · Queen")
    }

    @Test("a song with a genre and its own guests lists them after its length")
    func ownExtras() {
        let song = Hit(kind: .track, title: "Get Lucky") {
            $0.subtitle = "Daft Punk"
            $0.durationSeconds = 369
            $0.genre = "Disco"
            $0.featuredArtists = ["Pharrell"]
        }

        #expect(song.facts.map(\.label) == ["Length", "Genre", "Featuring"])
        #expect(song.line == "Song · Daft Punk feat. Pharrell")
    }
}
