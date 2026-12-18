import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct OpenAPIUnreleasedCardTests {
    private let baseURL = URL(string: "https://api.altune.test") ?? URL(fileURLWithPath: "/")

    private func servers(_ transport: StubTransport) -> SearchServers {
        LiveSearch.servers(
            serverURL: baseURL, transport: transport, tokens: FixedTokens(token: "tok-1"))
    }

    @Test("an unreleased hit carries what its card needs: audio links, Genius page, owned track")
    func cardFields() async throws {
        let item = Schema.UnreleasedSearchItemDTO(
            artist: .init(externalId: "7", name: "Ada Artist", provider: .genius),
            audioLinks: [
                .init(externalId: "v1", provider: .youtube, url: "https://yt.test/v1"),
                .init(externalId: "", provider: .youtube, url: "https://yt.test/none"),
                .init(externalId: "v3", provider: .youtube, url: ""),
                .init(externalId: "v4", provider: .soundcloud, url: "https://new.test/v4"),
            ],
            bestVersionTitle: "Lost Demo (Final)",
            coverUrl: "https://img.test/c.jpg",
            extras: Schema.ExtrasDTO(ownedAcquisitionStatus: .pending, ownedTrackId: "t-9"),
            geniusId: 4242,
            geniusUrl: "https://genius.test/lost-demo",
            hasMedia: true,
            identityKey: "u-1",
            offStreaming: false,
            qualityRank: 0,
            title: "Lost Demo",
            versions: [])
        let body = WireBody.encoded(WireBody.unreleasedSearch([item]))
        let transport = StubTransport(
            json: UnknownWireValue.replacing(
                "provider", "soundcloud", with: "somenewsite", in: body))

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
        let transport = StubTransport(wire: WireBody.unreleasedSearch([WireBody.unreleasedFound()]))

        let hit = try #require(
            try await servers(transport).search.unreleased(matching: "daft").first)

        #expect(hit.ownership == nil)
        #expect(hit.audioLinks.isEmpty)
        #expect(hit.geniusURL == nil)
        #expect(UnreleasedCard.state(for: hit, artistName: "Daft Punk") == .open)
    }

    @Test("a result carries the confidence the server gave it")
    func resultConfidence() async throws {
        let transport = StubTransport(wire: WireBody.page([WireBody.hit()]))

        let page = try await servers(transport).search.search(
            SearchRequest(query: "daft", limit: 20))

        #expect(page.results.first?.confidence == .high)
    }
}
