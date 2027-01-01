import AltuneSearch
import AltuneShared
import Foundation
import Testing

@Suite(
    "Unreleased songs from the server keep only what their cards can use", .timeLimit(.minutes(1)))
struct UnreleasedWireTests {

    private func firstHit(_ transport: StubTransport) async -> UnreleasedHit? {
        try? await Rig.liveServers(transport).catalog.search.unreleased(matching: "ada").first
    }

    @Test("an unreleased hit carries what its card needs: audio links, Genius page, owned track")
    func cardFields() async throws {
        let item = Schema.UnreleasedSongDTO(
            artistName: "Ada Artist",
            audioLinks: [
                .init(externalId: "v1", provider: .youtube, url: "https://yt.test/v1"),
                .init(externalId: "", provider: .youtube, url: "https://yt.test/none"),
                .init(externalId: "v3", provider: .youtube, url: ""),
                .init(externalId: "v4", provider: .soundcloud, url: "https://new.test/v4"),
            ],
            bestVersionTitle: "Lost Demo (Final)",
            coverUrl: "https://img.test/c.jpg",
            geniusUrl: "https://genius.test/lost-demo",
            hasMedia: true,
            identityKey: "u-1",
            offStreaming: false,
            owned: .init(status: .pending, trackId: "t-9"),
            title: "Lost Demo",
            versions: [])
        let body = WireBody.encoded(WireBody.unreleasedSearch([item]))
        let transport = StubTransport(
            json: UnknownWireValue(field: "provider", known: "soundcloud", unknown: "somenewsite")
                .swapped(in: body))

        let hit = await firstHit(transport)

        #expect(hit?.title == "Lost Demo")
        #expect(hit?.artistName == "Ada Artist")
        #expect(hit?.coverURL == URL(string: "https://img.test/c.jpg"))
        #expect(hit?.geniusURL == URL(string: "https://genius.test/lost-demo"))
        #expect(hit?.bestVersionTitle == "Lost Demo (Final)")
        #expect(hit?.audioLinks == [HitSource(provider: "youtube", externalID: "v1")])
        #expect(hit?.ownership == Ownership(trackID: "t-9", status: .pending))
        #expect(hit?.offStreaming == false)
    }

    @Test("an unreleased hit with an empty release date or artist name has none")
    func emptyTextIsNone() async throws {
        let item = Schema.UnreleasedSongDTO(
            artistName: "",
            audioLinks: [],
            bestVersionTitle: "",
            hasMedia: false,
            identityKey: "u-1",
            offStreaming: false,
            releaseDate: "",
            title: "Lost Demo",
            versions: [])
        let transport = StubTransport(wire: WireBody.unreleasedSearch([item]))

        let hit = await firstHit(transport)

        #expect(hit?.title == "Lost Demo")
        #expect(hit?.artistName == nil)
        #expect(hit?.releaseDate == nil)
        #expect(hit?.bestVersionTitle == nil)
        #expect(hit?.coverURL == nil)
        #expect(hit?.geniusURL == nil)
        #expect(hit?.openURL == nil)
        #expect(hit?.openHost == nil)
        #expect(hit?.quality == nil)
        #expect(hit?.versions.isEmpty == true)
        #expect(hit?.audioLinks.isEmpty == true)
        #expect(hit?.ownership == nil)
        #expect(hit?.offStreaming == false)
    }

    @Test("an unreleased hit and its versions with an empty quality, label or best title have none")
    func emptyCardTextIsNone() async throws {
        let item = Schema.UnreleasedSongDTO(
            artistName: "Ada Artist",
            audioLinks: [],
            bestVersionTitle: "",
            hasMedia: false,
            identityKey: "u-1",
            offStreaming: false,
            quality: "",
            title: "Lost Demo",
            versions: [
                Schema.UnreleasedSongVersion(
                    audioLinks: [], label: "", quality: "", title: "Take 1")
            ])
        let transport = StubTransport(wire: WireBody.unreleasedSearch([item]))

        let hit = await firstHit(transport)

        #expect(hit?.title == "Lost Demo")
        #expect(hit?.quality == nil)
        #expect(hit?.bestVersionTitle == nil)
        #expect(hit?.versions == [UnreleasedVersion(title: "Take 1")])
    }

    @Test("an unreleased hit nobody owns has no ownership and no links")
    func withoutOwner() async throws {
        let transport = StubTransport(wire: WireBody.unreleasedSearch([WireBody.unreleasedFound()]))

        let hit = await firstHit(transport)

        #expect(hit?.title == "Leak")
        #expect(hit?.ownership == nil)
        #expect(hit?.audioLinks == [])
        #expect(hit?.geniusURL == nil)
    }

    @Test(
        "a link that is not an http or https web address is dropped",
        arguments: ["javascript:alert(1)", "ftp://open.test/leak"]
    )
    func unreleasedLinkIsWebOnly(link: String) async throws {
        let transport = StubTransport(
            wire: WireBody.unreleasedSearch([WireBody.unreleasedFound(openURL: link)]))

        let hit = await firstHit(transport)

        #expect(hit?.title == "Leak")
        #expect(hit?.openURL == nil)
        #expect(hit?.openHost == "open.test")
    }
}
