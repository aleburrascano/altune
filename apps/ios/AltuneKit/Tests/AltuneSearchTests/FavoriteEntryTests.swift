import AltuneSearch
import Testing

@Suite(
    "A favourite falls in the section of its kind unless the server names one",
    .timeLimit(.minutes(1)))
struct FavoriteEntryTests {
    @Test("a favourite with no section takes its kind's section, and other kinds have none")
    func section() {
        let track = FavoriteRef(kind: .track, title: "Song")
        let other = FavoriteRef(kind: .other, title: "Thing")
        let named = FavoriteRef(kind: .track, title: "Song") { $0.section = .playlist }

        #expect(track.section == .track)
        #expect(other.section == nil)
        #expect(named.section == .playlist)
    }
}
