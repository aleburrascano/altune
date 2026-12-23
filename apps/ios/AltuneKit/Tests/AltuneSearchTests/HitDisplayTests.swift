import AltuneSearch
import Foundation
import Testing

@Suite("A result row names its kind, artist and year", .timeLimit(.minutes(1)))
struct HitDisplayTests {
    @Test(
        "a hit's line names its kind, artist and year",
        arguments: [
            (Fixture.track("t1"), "Song · Daft Punk"),
            (Fixture.album("a1"), "Album · Daft Punk · 2001"),
            (Fixture.artist("r1"), "Artist"),
            (
                Hit(kind: .other, title: "x") { $0.subtitle = "y" }, "Result · y"
            ),
            (
                Hit(kind: .track, title: "x") {
                    $0.subtitle = "A"
                    $0.featuredArtists = ["B", "C"]
                },
                "Song · A feat. B, C"
            ),
            (Hit(kind: .track, title: "x"), "Song"),
        ]
    )
    func line(hit: Hit, text: String) {
        #expect(hit.line == text)
    }

    @Test("a row's list id comes from its kind, first source and place, or its title with none")
    func listID() {
        let sourced = Fixture.track("t1")
        let bare = Hit(kind: .album, title: "Discovery")

        #expect(sourced.listID(at: 3) == "track-deezer-t1-3")
        #expect(sourced.listID(at: 4) != sourced.listID(at: 3))
        #expect(bare.listID(at: 0) == "album-none-Discovery-0-0")
    }

    @Test("kinds read as songs, albums and artists")
    func kindTitles() {
        #expect(HitKind.track.singularTitle == "Song")
        #expect(HitKind.track.pluralTitle == "Songs")
        #expect(HitKind.other.pluralTitle == "More results")
        #expect(HitKind.track.seeAllLabel == "See all songs")
        #expect(HitKind.other.seeAllLabel == "See all")
        #expect(HitKind.album.noneFoundText == "No albums found.")
        #expect(HitKind.other.noneFoundText == nil)
    }
}
