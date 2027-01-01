import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite("Wrong-album reports reach the events API", .timeLimit(.minutes(1)))
struct OpenAPIEnrichmentServerTests {

    @Test("a wrong-album report is one wrong_album event with its id and the result's details")
    func wrongAlbum() async throws {
        let transport = StubTransport(emptyReply: 204)
        let hit = Hit(kind: .track, title: "Get Lucky") {
            $0.sources = [HitSource(provider: "deezer", externalID: "100")]
            $0.resultSignature = "sig-1"
        }
        let report = WrongAlbumReport(
            eventID: "0a1b2c3d-0000-4000-8000-000000000001",
            occurredAt: Date(timeIntervalSince1970: 1_800_000_000), hit: hit)

        try await Rig.liveServers(transport).catalog.detail.reportWrongAlbum(report)

        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/search/events")
        let body = try #require(
            try JSONSerialization.jsonObject(with: Data(sent.body.utf8)) as? [String: Any])
        #expect(body["type"] as? String == "wrong_album")
        #expect(body["event_id"] as? String == "0a1b2c3d-0000-4000-8000-000000000001")
        #expect(body["client_occurred_at"] as? String == "2027-01-15T08:00:00Z")
        let payload = try #require(body["payload"] as? [String: String])
        #expect(
            payload == [
                "kind": "track", "provider": "deezer", "external_id": "100",
                "result_signature": "sig-1",
            ])
        #expect(sent.authorization == "Bearer tok-1")
    }

    @Test("a wrong-album report the server refuses says why")
    func wrongAlbumRefused() async {
        let transport = StubTransport(refusing: 429)
        let hit = Hit(kind: .track, title: "x")

        let result = await #expect(throws: RequestFailure.self) {
            try await Rig.liveServers(transport).catalog.detail.reportWrongAlbum(
                WrongAlbumReport(eventID: "e", occurredAt: Rig.start, hit: hit))
        }

        #expect(result == .refused(.rateLimited))
    }
}
