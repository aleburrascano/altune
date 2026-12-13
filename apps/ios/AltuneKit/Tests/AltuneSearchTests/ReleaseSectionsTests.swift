import AltuneSearch
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct ReleaseSectionsTests {
    private func release(_ id: String, _ type: RecordType) -> Hit {
        Hit(
            kind: .album, title: "Release \(id)", favoriteKey: "fav-\(id)",
            sources: [Fixture.source(id)], recordType: type)
    }

    private func titles(_ section: ReleaseSection) -> [String] {
        guard case .items(let hits) = section.view else { return [] }
        return hits.map(\.title)
    }

    @Test("releases split into albums, singles and EPs, and compilations, in that order")
    func order() {
        let hits = [
            release("c1", .compilation), release("s1", .single), release("a1", .album),
            release("e1", .extendedPlay),
        ]

        let sections = ListView.items(hits).releaseSections

        #expect(sections.map(\.group) == [.albums, .singles, .compilations])
        #expect(
            sections.map(titles) == [["Release a1"], ["Release s1", "Release e1"], ["Release c1"]])
    }

    @Test("an unknown type is listed under albums, in the server's order")
    func unknownIsAlbum() {
        let hits = [release("a1", .album), release("u1", .unknown), release("a2", .album)]

        let sections = ListView.items(hits).releaseSections

        #expect(sections.map(\.group) == [.albums])
        #expect(titles(sections[0]) == ["Release a1", "Release u1", "Release a2"])
    }

    @Test("a section with no releases is left out")
    func emptySectionsDropped() {
        let sections = ListView.items([release("e1", .extendedPlay), release("s1", .single)])
            .releaseSections

        #expect(sections.map(\.group) == [.singles])
        #expect(titles(sections[0]) == ["Release e1", "Release s1"])
    }

    @Test("a list that is not showing items stays one albums section with its own state")
    func otherStatesStayOneSection() {
        let states: [ListView] = [.loading, .error("Couldn't load."), .pending, .failed, .empty]

        for state in states {
            #expect(state.releaseSections == [ReleaseSection(group: .albums, view: state)])
        }
    }

    @Test("section titles are the shared strings")
    func titlesAreShared() {
        #expect(
            ReleaseGroup.allCases.map(\.title) == ["Albums", "Singles and EPs", "Compilations"])
    }

    @Test("the artist model gives its albums as sections")
    func modelSections() async throws {
        let rig = Rig()
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        let albums = [release("c1", .compilation), release("a1", .album)]
        await rig.detail.set(
            content: .success(
                ArtistContent(topTracks: HitList(items: []), albums: HitList(items: albums))))
        let model = rig.feature.makeArtistDetail(try #require(DetailTarget(hit: artist)))

        await model.load()

        #expect(model.releaseSections.map(\.group) == [.albums, .compilations])
    }
}
