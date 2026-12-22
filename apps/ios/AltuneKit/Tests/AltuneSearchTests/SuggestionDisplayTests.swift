import AltuneSearch
import Testing

@Suite("A suggestion is labelled by its kind", .timeLimit(.minutes(1)))
struct SuggestionDisplayTests {
    @Test(
        "artists, tracks and albums are named, and queries and others say search",
        arguments: [
            (SuggestionKind.artist, "Artist"), (.track, "Song"), (.album, "Album"),
            (.query, "Search"), (.other, "Search"),
        ])
    func label(kind: SuggestionKind, label: String) {
        #expect(kind.label == label)
    }
}
