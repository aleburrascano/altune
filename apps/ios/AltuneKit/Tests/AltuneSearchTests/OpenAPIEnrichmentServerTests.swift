import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "Extras and wrong-album reports reach the enrichment and events API", .timeLimit(.minutes(1)))
struct OpenAPIEnrichmentServerTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test("MusicBrainz's year is used only when it has content and a real year")
    func releaseYear() async throws {
        let lookup = EnrichmentLookup(kind: .album, title: "Discovery") {
            $0.subtitle = "Daft Punk"
            $0.mbid = "mb-1"
        }

        let found = StubTransport(wire: WireBody.musicBrainz(year: 2001))
        let year = try await servers(found).catalog.detail.releaseYear(of: lookup)
        let empty = StubTransport(wire: WireBody.musicBrainz(year: 2001, hasContent: false))
        let none = try await servers(empty).catalog.detail.releaseYear(of: lookup)
        let zero = StubTransport(wire: WireBody.musicBrainz(year: 0))
        let unknown = try await servers(zero).catalog.detail.releaseYear(of: lookup)

        #expect(year == 2001)
        #expect(none == nil)
        #expect(unknown == nil)
        let sent = try #require(found.requests.first)
        #expect(sent.path == "/v1/discovery/enrichment")
        #expect(
            sent.query == [
                "kind": "album", "title": "Discovery", "subtitle": "Daft Punk", "mbid": "mb-1",
            ])
    }

    @Test("Deezer's guests are used only when it has content")
    func guestArtists() async throws {
        let lookup = EnrichmentLookup(kind: .track, title: "Get Lucky")

        let found = StubTransport(
            wire: WireBody.deezer(guests: ["Pharrell Williams", "Nile Rodgers"]))
        let guests = try await servers(found).catalog.detail.guestArtists(of: lookup)
        let empty = StubTransport(wire: WireBody.deezer(guests: ["Someone"], hasContent: false))
        let none = try await servers(empty).catalog.detail.guestArtists(of: lookup)

        #expect(guests == ["Pharrell Williams", "Nile Rodgers"])
        #expect(none.isEmpty)
        let sent = try #require(found.requests.first)
        #expect(sent.path == "/v1/discovery/enrichment/deezer")
        #expect(sent.query == ["kind": "track", "title": "Get Lucky"])
    }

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

        try await servers(transport).catalog.detail.reportWrongAlbum(report)

        let sent = try #require(transport.requests.first)
        #expect(sent.method == "POST")
        #expect(sent.path == "/v1/discovery/events")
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
            try await servers(transport).catalog.detail.reportWrongAlbum(
                WrongAlbumReport(eventID: "e", occurredAt: Rig.start, hit: hit))
        }

        #expect(result == .refused(.rateLimited))
    }
}
