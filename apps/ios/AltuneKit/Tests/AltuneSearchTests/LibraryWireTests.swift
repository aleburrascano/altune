import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite("Library tracks from the server keep their status", .timeLimit(.minutes(1)))
struct LibraryWireTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test("a library track with a status the app does not know reads as downloading")
    func libraryUnknownStatus() async throws {
        let body = WireBody.encoded(WireBody.tracks([WireBody.track(status: .ready)]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing(
                "acquisition_status", "ready", with: "quarantined", in: body))

        let page = try await servers(transport).detail.libraryTracks(
            .album(identityKey: "k"), .rereading(nil))

        #expect(
            page.items == [
                LibraryTrack(
                    id: "u1", title: "Song", artist: "Daft Punk", album: nil,
                    durationSeconds: 245, status: .pending)
            ])
        #expect(page.items.first.map(LibraryRowValue.init)?.status == "4:05 · Downloading…")
    }
}
