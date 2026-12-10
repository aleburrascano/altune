import AltuneSearch
import AltuneShared
import Foundation
import Testing

/// The fields the unreleased card and a result's confidence read from the server's replies.
@Suite(.timeLimit(.minutes(1)))
struct OpenAPIUnreleasedCardTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test("an unreleased hit carries what its card needs: audio links, Genius page, owned track")
    func cardFields() async throws {
        let item = """
            {"genius_id":4242,"title":"Lost Demo","cover_url":"https://img.test/c.jpg",
             "genius_url":"https://genius.test/lost-demo","release_date":null,"has_media":true,
             "quality":null,"quality_rank":0,"tracker_key":null,"off_streaming":false,
             "audio_links":[
               {"provider":"youtube","external_id":"v1","url":"https://yt.test/v1"},
               {"provider":"youtube","external_id":"","url":"https://yt.test/none"},
               {"provider":"youtube","external_id":"v3","url":""},
               {"provider":"somenewsite","external_id":"v4","url":"https://new.test/v4"}],
             "extras":{"owned_track_id":"t-9","owned_acquisition_status":"pending"},
             "best_version_title":"Lost Demo (Final)","identity_key":"u-1",
             "open_url":null,"open_host":null,"versions":[],
             "artist":{"provider":"genius","external_id":"7","name":"Ada Artist"}}
            """
        let transport = StubTransport(json: "{\"items\":[\(item)]}")

        let hit = try #require(
            try await servers(transport).search.unreleased(matching: "ada").first)

        #expect(hit.geniusURL == URL(string: "https://genius.test/lost-demo"))
        #expect(hit.bestVersionTitle == "Lost Demo (Final)")
        #expect(hit.audioLinks == [HitSource(provider: "youtube", externalID: "v1")])
        #expect(hit.ownership == Ownership(trackID: "t-9", status: .pending))
        #expect(UnreleasedCard.state(for: hit, artistName: "Ada Artist") == .saving)
    }

    @Test("an unreleased hit nobody owns has no ownership and no links")
    func withoutOwner() async throws {
        let transport = StubTransport(json: "{\"items\":[\(Json.unreleased(artist: true))]}")

        let hit = try #require(
            try await servers(transport).search.unreleased(matching: "daft").first)

        #expect(hit.ownership == nil)
        #expect(hit.audioLinks.isEmpty)
        #expect(hit.geniusURL == nil)
        #expect(UnreleasedCard.state(for: hit, artistName: "Daft Punk") == .open)
    }

    @Test("a result carries the confidence the server gave it")
    func resultConfidence() async throws {
        let transport = StubTransport(json: Json.page([Json.hit()]))

        let page = try await servers(transport).search.search(
            SearchRequest(query: "daft", limit: 20))

        #expect(page.results.first?.confidence == .high)
    }
}
