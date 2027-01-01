import AltuneSearch
import AltuneShared
import AltuneStrings
import Foundation
import Testing

@MainActor
@Suite("A page finds its item by kind and source in one find", .timeLimit(.minutes(1)))
struct HitResolutionTests {
    private let target = DetailTarget(
        kind: .track, source: HitSource(provider: "youtube", externalID: "queen-song"),
        query: "Bohemian Rhapsody Queen")

    private func transport(answering find: Schema.FindResponse) -> StubTransport {
        StubTransport { sent in
            sent.path == "/v1/search" ? .wire(200, find) : .empty(204)
        }
    }

    private func phase(through transport: StubTransport) async -> ResolutionPhase {
        let model = Rig.feature(servers: Rig.liveServers(transport)).makeTrackDetail(target)
        await model.load()
        model.stopPolling()
        return model.resolution.phase
    }

    private func searches(_ transport: StubTransport) -> [StubTransport.Sent] {
        transport.requests.filter { $0.path.hasSuffix("search") }
    }

    @Test("a song the find holds in its Songs section opens, asked for by its name")
    func foundInSection() async throws {
        let song = WireBody.found(id: "queen-song") {
            $0.title = "Bohemian Rhapsody"
            $0.artists = ["Queen"]
        }
        let transport = transport(
            answering: WireBody.find(
                top: WireBody.found(kind: .artist, id: "UCq"),
                [WireBody.foundSection(kind: .track, items: [song])]))

        let shown = await phase(through: transport)

        let expected = Hit(kind: .track, title: "Bohemian Rhapsody") {
            $0.subtitle = "Queen"
            $0.imageURL = URL(string: "https://img.altune.test/queen-song.jpg")
            $0.identityKey = "identity-queen-song"
            $0.favoriteKey = "fav-queen-song"
            $0.sources = [HitSource(provider: "youtube", externalID: "queen-song")]
            $0.explicit = false
        }
        #expect(shown == .ready(expected))
        #expect(searches(transport).map(\.path) == ["/v1/search"])
        #expect(searches(transport).first?.query == ["q": "Bohemian Rhapsody Queen"])
    }

    @Test("an album with the song's id is not the song, so the page is missing")
    func otherKindIsMissing() async throws {
        let album = WireBody.found(kind: .album, id: "queen-song")
        let transport = transport(
            answering: WireBody.find(top: album, [WireBody.foundSection(kind: .album, items: [])]))

        let shown = await phase(through: transport)

        #expect(shown == .missing)
    }

    @Test("a find the server refuses with 503 shows that the page could not load")
    func refusedFind() async throws {
        let transport = StubTransport { sent in
            sent.path == "/v1/search" ? .wire(503, WireBody.problem(status: 503)) : .empty(204)
        }

        let shown = await phase(through: transport)

        guard case .failed = shown else {
            Issue.record("the page shows \(shown), not a failure")
            return
        }
        #expect(searches(transport).map(\.path) == ["/v1/search"])
    }

    @Test("an album opened from results reads the album route alone, with no find")
    func albumFromItsRoute() async throws {
        let transport = StubTransport { sent in
            sent.path == "/v1/search/albums/MPREb_damn"
                ? .json(200, AlbumWire.damn) : .empty(204)
        }
        let album = DetailTarget(
            kind: .album, source: AlbumWire.source, query: "DAMN. Kendrick Lamar")
        let model = Rig.feature(servers: Rig.liveServers(transport)).makeAlbumDetail(album)

        await model.load()
        model.stopPolling()

        let paths = transport.requests.map(\.path)
        #expect(model.resolution.phase.title == "DAMN.")
        #expect(paths.filter { $0 == "/v1/search/albums/MPREb_damn" }.count == 1)
        #expect(!paths.contains("/v1/search"))
        #expect(model.buttons.playTitle == Strings.Search.Album.PlayAll.action(count: 1))
        #expect(model.buttons.saveAllTitle == Strings.Search.Album.SaveAll.action(count: 1))
    }
}

extension ResolutionPhase {
    fileprivate var title: String? {
        guard case .ready(let hit) = self else { return nil }
        return hit.title
    }
}
