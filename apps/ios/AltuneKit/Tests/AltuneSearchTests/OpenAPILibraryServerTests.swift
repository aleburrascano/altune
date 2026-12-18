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
        let hit = Hit(
            kind: .track, title: "One More Time", subtitle: "Daft Punk",
            sources: [HitSource(provider: "deezer", externalID: "9")],
            year: 2000, durationSeconds: 320, album: "Discovery", isrc: "FR1",
            featuredArtists: ["Romanthony"])

        let saved = try await servers(transport).library.addTrack(NewTrack(hit: hit))

        #expect(saved == SavedTrack(id: "u7", status: .pending))
        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/tracks")
        let body = try #require(
            try JSONSerialization.jsonObject(with: Data(sent.body.utf8)) as? [String: Any])
        #expect(body["title"] as? String == "One More Time")
        #expect(body["artist"] as? String == "Daft Punk")
        #expect(body["duration_seconds"] as? Int == 320)
        #expect(body["isrc"] as? String == "FR1")
        let sources = try #require(body["sources"] as? [[String: String]])
        #expect(sources == [["provider": "deezer", "external_id": "9"]])
        let featured = try #require(body["featured_artists"] as? [[String: String]])
        #expect(featured == [["name": "Romanthony"]])
    }

    @Test(
        "a save that is refused says why",
        arguments: [
            (429, RequestFailure.refused(.rateLimited)),
            (413, .refused(.rejected)),
            (503, .refused(.server)),
        ]
    )
    func addTrackRefused(status: Int, failure: RequestFailure) async {
        let transport = StubTransport(refusing: status)

        let result = await #expect(throws: RequestFailure.self) {
            try await servers(transport).library.addTrack(
                NewTrack(hit: Hit(kind: .track, title: "x")))
        }

        #expect(result == failure)
    }

    @Test("a retry posts to the track's own address")
    func retryDownload() async throws {
        let transport = StubTransport(emptyReply: 202)

        let outcome = try await servers(transport).library.retryDownload(trackID: "a b")

        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/tracks/a%20b/retry")
        #expect(outcome == .started)
    }

    @Test(
        "a retry of a track that is not failed or no longer there says so",
        arguments: [(409, RetryOutcome.notFailed), (404, .gone)]
    )
    func retryRefused(status: Int, outcome: RetryOutcome) async throws {
        let transport = StubTransport(refusing: status)

        let answer = try await servers(transport).library.retryDownload(trackID: "u1")

        #expect(answer == outcome)
    }
}
