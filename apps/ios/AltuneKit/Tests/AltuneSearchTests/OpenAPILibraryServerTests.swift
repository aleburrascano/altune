import AltuneAPI
import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite("Saving a track and retrying its download reach the library API", .timeLimit(.minutes(1)))
struct OpenAPILibraryServerTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test(
        "a saved track is posted with every field and read back with its status",
        arguments: [200, 201]
    )
    func addTrack(status: Int) async throws {
        let transport = StubTransport(
            status: status, wire: WireBody.track(status: .pending, id: "u7"))
        let hit = Hit(kind: .track, title: "One More Time") {
            $0.subtitle = "Daft Punk"
            $0.imageURL = URL(string: "https://img.altune.test/omt.jpg")
            $0.sources = [HitSource(provider: "deezer", externalID: "9")]
            $0.year = 2000
            $0.durationSeconds = 320
            $0.explicit = true
            $0.album = "Discovery"
            $0.isrc = "FR1"
            $0.genre = "House"
            $0.mbid = "mb-1"
            $0.trackNumber = 1
            $0.featuredArtists = ["Romanthony"]
        }

        let saved = try await servers(transport).collection.library.addTrack(NewTrack(hit: hit))

        #expect(saved == SavedTrack(id: "u7", status: .pending))
        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/tracks")
        let body = try JSONDecoder().decode(
            Schema.CreateTrackRequest.self, from: Data(sent.body.utf8))
        #expect(
            body
                == Schema.CreateTrackRequest(
                    album: "Discovery", artist: "Daft Punk",
                    artworkUrl: "https://img.altune.test/omt.jpg", durationSeconds: 320,
                    explicit: true, featuredArtists: [.init(name: "Romanthony")], genre: "House",
                    isrc: "FR1", mbid: "mb-1",
                    sources: [.init(externalId: "9", provider: "deezer")], title: "One More Time",
                    trackNumber: 1, year: 2000))
    }

    @Test("a save that is refused says why")
    func addTrackRefused() async {
        let transport = StubTransport(refusing: 413)

        let result = await #expect(throws: RequestFailure.self) {
            try await servers(transport).collection.library.addTrack(
                NewTrack(hit: Hit(kind: .track, title: "x")))
        }

        #expect(result == .refused(.rejected))
    }

    @Test("a retry posts to the track's own address")
    func retryDownload() async throws {
        let transport = StubTransport(emptyReply: 202)

        _ = try await servers(transport).collection.library.retryDownload(trackID: "a b")

        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/tracks/a%20b/retry")
    }
}
