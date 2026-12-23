import AltuneSearch
import Testing

@Suite("A detail line joins its parts in order with a dot", .timeLimit(.minutes(1)))
struct DetailLineTests {
    @Test(
        "one part stands alone, and each further part follows a dot",
        arguments: [
            (nil, "Daft Punk"),
            ("Discovery", "Daft Punk · Discovery"),
        ] as [(album: String?, line: String)])
    func joining(album: String?, line: String) {
        let row = LibraryRowValue(
            LibraryTrack(id: "u1", title: "Song") {
                $0.artist = "Daft Punk"
                $0.album = album
            })

        #expect(row.line == line)
    }
}
