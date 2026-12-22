import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import Foundation
import Testing

@MainActor
@Suite("Find music: a person searches, opens a result and saves it", .timeLimit(.minutes(1)))
struct SearchFeatureTests {
    let rig = Rig()

    @Test("a person types a query, sees the results, opens a song and saves it")
    func findAndSaveASong() async throws {
        let song = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([song, Fixture.album("a1")]) }
        let search = rig.searchModel()

        await search.submit("daft punk")
        let results = try #require(search.results)
        let row = search.rows.row(for: results.hits[0], at: 0)
        let page = rig.feature.makeTrackDetail(try #require(row.detail))
        await page.load()
        let hit = try #require(page.resolution.hit)
        await page.rows.save(hit)
        page.stopPolling()

        #expect(results.view == .results)
        #expect(hit == song)
        #expect(await rig.library.log.calls.map(\.sent) == [SentTrack(fixtureSong: "t1")])
        #expect(page.rows.failure == nil)
    }

    @Test("a person opens an artist, sees the releases, then searches the unreleased songs")
    func browseAnArtist() async throws {
        let artist = Fixture.artist("r1")
        let single = Hit(
            kind: .album, title: "Single", sources: [Fixture.source("s1")], recordType: .single)
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        await rig.detail.set(
            content: .success(
                ArtistContent(
                    topTracks: HitList(items: []),
                    albums: HitList(items: [Fixture.album("a1"), single]))))
        await rig.detail.onUnreleased { query in
            let titles = query.isEmpty ? ["Leak a", "Leak b"] : ["Leak b"]
            return .success(
                UnreleasedList(
                    items: titles.map { UnreleasedHit(identityKey: IdentityKey($0), title: $0) },
                    isPending: false))
        }
        let target = try #require(DetailTarget(hit: artist))

        let page = rig.feature.makeArtistDetail(target)
        await page.load()
        let list = rig.feature.makeUnreleasedList(target)
        await list.load()
        list.edit("b")
        try await rig.clock.waitForSleepers(1)
        rig.clock.advance(by: UnreleasedQuery.searchDebounceSeconds)
        await list.settled()

        #expect(page.releaseSections.map(\.group) == [.albums, .singles])
        #expect(page.unreleasedRail.map(\.id) == ["Leak a", "Leak b"])
        #expect(list.view.rows.map(\.id) == ["Leak b"])
    }

    @Test("a person opens a favourite: its page when it has a source, else a search for it")
    func openAFavourite() async throws {
        let song = Fixture.track("t1")
        await rig.favorites.holding([
            FavoriteEntry(
                key: "fav-1",
                ref: FavoriteRef(
                    kind: .track, title: song.title, subtitle: "Daft Punk", imageURL: nil,
                    source: Fixture.source("t1"))),
            FavoriteEntry(
                key: "fav-2",
                ref: FavoriteRef(
                    kind: .album, title: "Homework", subtitle: "Daft Punk",
                    imageURL: nil)),
        ])
        await rig.search.onSearch { _ in Fixture.page([song]) }
        let favorites = rig.feature.makeFavoritesModel()

        await favorites.load()
        let groups = try #require(favorites.state.value).groups
        let openings = groups.flatMap(\.entries).map(\.opening)
        guard case .detail(let target) = openings.last else {
            Issue.record("the sourced favourite does not open its page")
            return
        }
        let page = rig.feature.makeTrackDetail(target)
        await page.load()
        let search = rig.searchModel()
        if case .search(let query) = openings.first { await search.submit(query) }

        #expect(groups.map(\.section) == [.album, .track])
        #expect(page.resolution.hit == song)
        #expect(openings.first == .search("Homework Daft Punk"))
        #expect(search.committed == "Homework Daft Punk")
        #expect(search.results?.view == .results)
    }
}
