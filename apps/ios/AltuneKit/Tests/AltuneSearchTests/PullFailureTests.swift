import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Testing

private let failed = "Couldn't refresh. The server had a problem. Pull down to try again."

@MainActor
@Suite("A pull that fails says so on every page that can be pulled", .timeLimit(.minutes(1)))
struct PullFailureTests {
    let rig = Rig()

    @Test("a track page's failed pull says so, and the next pull that works clears it")
    func trackPage() async throws {
        let track = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([track]) }
        let model = rig.feature.makeTrackDetail(try Rig.target(track))
        await model.load()
        await rig.search.onSearch { _ in .failure(.refused(.server)) }

        await model.refresh()
        let shown = model.refreshFailure
        await rig.search.onSearch { _ in Fixture.page([track]) }
        await model.refresh()
        model.stopPolling()

        #expect(shown == failed)
        #expect(model.refreshFailure == nil)
    }

    @Test("an album page's failed pull says so, and the next pull that works clears it")
    func albumPage() async throws {
        let album = Fixture.album("a1")
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: [])))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))
        await model.load()
        await rig.detail.set(albumPage: .failure(.refused(.server)))

        await model.refresh()
        let shown = model.refreshFailure
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: [])))
        await model.refresh()
        model.stopPolling()

        #expect(shown == failed)
        #expect(model.refreshFailure == nil)
    }

    @Test("an artist page's failed pull says so, and the next pull that works clears it")
    func artistPage() async throws {
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        let model = rig.feature.makeArtistDetail(try Rig.target(artist))
        await model.load()
        await rig.detail.set(content: .failure(.refused(.server)))

        await model.refresh()
        let shown = model.refreshFailure
        await rig.detail.set(
            content: .success(
                ArtistContent(topTracks: HitList(items: []), albums: HitList(items: []))))
        await model.refresh()

        #expect(shown == failed)
        #expect(model.refreshFailure == nil)
    }

    @Test("a failed pull on recent searches says so, and the next pull that works clears it")
    func recentSearches() async {
        await rig.search.onHistory { [HistoryEntry(query: "daft")] }
        let model = rig.searchModel()
        await model.refresh()
        await rig.search.onHistory { .failure(.refused(.server)) }

        await model.refresh()
        let shown = model.recent.refreshFailure
        await rig.search.onHistory { [HistoryEntry(query: "daft")] }
        await model.refresh()

        #expect(shown == failed)
        #expect(model.recent.refreshFailure == nil)
    }
}
