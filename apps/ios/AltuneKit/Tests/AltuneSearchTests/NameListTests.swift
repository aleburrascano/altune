import AltuneSearch
import Testing

@Suite("A list of names is joined with commas", .timeLimit(.minutes(1)))
struct NameListTests {
    @Test(
        "one guest stands alone, and each further guest follows a comma",
        arguments: [
            (["B"], "Song · A feat. B"),
            (["B", "C"], "Song · A feat. B, C"),
            (["B", "C", "D"], "Song · A feat. B, C, D"),
        ])
    func joining(guests: [String], line: String) {
        let hit = Hit(kind: .track, title: "x") {
            $0.subtitle = "A"
            $0.featuredArtists = guests
        }

        #expect(hit.line == line)
    }
}
