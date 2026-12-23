import AltuneSearch
import Foundation
import Testing

@Suite("A library row says the track's status", .timeLimit(.minutes(1)))
struct LibraryRowValueTests {
    @Test("a library row says its status")
    func libraryRow() {
        let row = LibraryRowValue(
            LibraryTrack(id: "u1", title: "Song") {
                $0.artist = "Daft Punk"
                $0.album = "Discovery"
                $0.durationSeconds = 65
                $0.status = .failed
            })

        #expect(row.line == "Daft Punk · Discovery")
        #expect(row.status == "1:05 · Download failed. Retry it in your library.")
    }

    @Test("a downloading library row says it is downloading")
    func downloadingRow() {
        let row = LibraryRowValue(
            LibraryTrack(id: "u1", title: "Song") {
                $0.artist = "Daft Punk"
                $0.durationSeconds = 245
                $0.status = .pending
            })

        #expect(row.status == "4:05 · Downloading…")
    }
}
