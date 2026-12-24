import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite("Library tracks from the server keep their status", .timeLimit(.minutes(1)))
struct LibraryWireTests {

    @Test("a library track with a status the app does not know reads as downloading")
    func libraryUnknownStatus() async throws {
        let body = WireBody.encoded(WireBody.tracks([WireBody.track(status: .ready)]))
        let transport = StubTransport(
            json: UnknownWireValue(
                field: "acquisition_status", known: "ready", unknown: "quarantined"
            ).swapped(in: body))

        let page = try await Rig.liveServers(transport).catalog.detail.libraryTracks(
            .album(identityKey: "k"), .rereading(nil))

        #expect(
            page.items == [
                LibraryTrack(id: "u1", title: "Song") {
                    $0.artist = "Daft Punk"
                    $0.durationSeconds = 245
                    $0.status = .pending
                }
            ])
    }
}
