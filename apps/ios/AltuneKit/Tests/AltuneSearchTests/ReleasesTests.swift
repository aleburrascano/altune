import AltuneSearch
import Foundation
import Testing

@MainActor
@Suite("An artist's releases are grouped by type", .timeLimit(.minutes(1)))
struct ReleasesTests {
    private func release(_ id: String, _ type: RecordType) -> Hit {
        Hit(kind: .album, title: "Release \(id)") {
            $0.favoriteKey = "fav-\(id)"
            $0.sources = [Fixture.source(id)]
            $0.recordType = type
        }
    }

    private let expectedGroup: [RecordType: ReleaseGroup] = [
        .album: .albums, .unknown: .albums, .single: .singles, .extendedPlay: .singles,
        .compilation: .compilations,
    ]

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

    @Test(
        "any list of releases keeps each release once, in its group, in the server's order",
        arguments: Seeded.releaseLists(seed: 4481, count: 80)
    )
    func sectionProperties(list: ReleaseList) {
        let hits = list.types.enumerated().map { release("r\($0.offset)", $0.element) }
        let groupOf: [String: ReleaseGroup] = Dictionary(
            uniqueKeysWithValues: list.types.enumerated().compactMap { item in
                expectedGroup[item.element].map { ("Release r\(item.offset)", $0) }
            })

        let sections = ListView.items(hits).releaseSections
        let groups = sections.map(\.group)
        let kept = sections.flatMap { section -> [Hit] in
            guard case .items(let items) = section.view else { return [] }
            #expect(!items.isEmpty)
            #expect(items.allSatisfy { groupOf[$0.title] == section.group })
            return items
        }

        #expect(groups == [ReleaseGroup.albums, .singles, .compilations].filter(groups.contains))
        #expect(kept.count == hits.count)
        #expect(Set(kept.map(\.title)).count == hits.count)
        for section in sections {
            guard case .items(let items) = section.view else { continue }
            #expect(items == hits.filter { groupOf[$0.title] == section.group })
        }
    }

    @Test("a list that is not showing items stays one albums section with its own state")
    func otherStatesStayOneSection() {
        let states: [ListView] = [.loading, .error("Couldn't load."), .pending, .failed, .empty]

        for state in states {
            #expect(state.releaseSections == [ReleaseSection(group: .albums, view: state)])
        }
    }
}
