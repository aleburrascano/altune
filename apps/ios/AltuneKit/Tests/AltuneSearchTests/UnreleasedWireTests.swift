import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "Unreleased songs from the server keep only what their cards can use", .timeLimit(.minutes(1)))
struct UnreleasedWireTests {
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
            try await servers(transport).catalog.search.unreleased(matching: "ada").first)

        #expect(
            hit
                == UnreleasedHit(identityKey: "u-1", title: "Lost Demo") {
                    $0.artistName = "Ada Artist"
                    $0.coverURL = URL(string: "https://img.test/c.jpg")
                    $0.geniusURL = URL(string: "https://genius.test/lost-demo")
                    $0.bestVersionTitle = "Lost Demo (Final)"
                    $0.audioLinks = [HitSource(provider: "youtube", externalID: "v1")]
                    $0.ownership = Ownership(trackID: "t-9", status: .pending)
                })
    }

    @Test("an unreleased hit with an empty release date or artist name has none")
    func emptyTextIsNone() async throws {
        let item = Schema.UnreleasedSearchItemDTO(
            artist: .init(externalId: "7", name: "", provider: .genius),
            audioLinks: [],
            bestVersionTitle: "",
            extras: Schema.ExtrasDTO(),
            identityKey: "u-1",
            offStreaming: false,
            qualityRank: 0,
            releaseDate: "",
            title: "Lost Demo",
            versions: [])
        let transport = StubTransport(wire: WireBody.unreleasedSearch([item]))

        let hit = try #require(
            try await servers(transport).catalog.search.unreleased(matching: "ada").first)

        #expect(hit == UnreleasedHit(identityKey: "u-1", title: "Lost Demo"))
    }

    @Test("an unreleased hit and its versions with an empty quality, label or best title have none")
    func emptyCardTextIsNone() async throws {
        let item = Schema.UnreleasedSearchItemDTO(
            artist: .init(externalId: "7", name: "Ada Artist", provider: .genius),
            audioLinks: [],
            bestVersionTitle: "",
            extras: Schema.ExtrasDTO(),
            identityKey: "u-1",
            offStreaming: false,
            quality: "",
            qualityRank: 0,
            title: "Lost Demo",
            versions: [
                Schema.UnreleasedVersionDTO(
                    extras: Schema.ExtrasDTO(), label: "", quality: "", title: "Take 1")
            ])
        let transport = StubTransport(wire: WireBody.unreleasedSearch([item]))

        let hit = try #require(
            try await servers(transport).catalog.search.unreleased(matching: "ada").first)

        #expect(
            hit
                == UnreleasedHit(identityKey: "u-1", title: "Lost Demo") {
                    $0.artistName = "Ada Artist"
                    $0.versions = [UnreleasedVersion(title: "Take 1")]
                })
    }

    @Test("an unreleased hit nobody owns has no ownership and no links")
    func withoutOwner() async throws {
        let transport = StubTransport(wire: WireBody.unreleasedSearch([WireBody.unreleasedFound()]))

        let hit = try #require(
            try await servers(transport).catalog.search.unreleased(matching: "daft").first)

        #expect(
            hit
                == UnreleasedHit(identityKey: "leak-1", title: "Leak") {
                    $0.artistName = "Daft Punk"
                    $0.releaseDate = "2027-01-01"
                    $0.quality = "Lossless"
                    $0.versions = [
                        UnreleasedVersion(title: "v1"),
                        UnreleasedVersion(title: "v2", label: "Snippet", quality: "Low"),
                    ]
                    $0.openURL = URL(string: "https://open.test/leak")
                    $0.openHost = "open.test"
                    $0.offStreaming = true
                    $0.bestVersionTitle = "Leak"
                })
    }

    @Test(
        "a link that is not an http or https web address is dropped",
        arguments: ["javascript:alert(1)", "ftp://open.test/leak"]
    )
    func unreleasedLinkIsWebOnly(link: String) async throws {
        let transport = StubTransport(
            wire: WireBody.unreleasedSearch([WireBody.unreleasedFound(openURL: link)]))

        let hits = try await servers(transport).catalog.search.unreleased(matching: "daft")

        #expect(
            hits == [
                UnreleasedHit(identityKey: "leak-1", title: "Leak") {
                    $0.artistName = "Daft Punk"
                    $0.releaseDate = "2027-01-01"
                    $0.quality = "Lossless"
                    $0.versions = [
                        UnreleasedVersion(title: "v1"),
                        UnreleasedVersion(title: "v2", label: "Snippet", quality: "Low"),
                    ]
                    $0.openHost = "open.test"
                    $0.offStreaming = true
                    $0.bestVersionTitle = "Leak"
                }
            ])
    }
}
