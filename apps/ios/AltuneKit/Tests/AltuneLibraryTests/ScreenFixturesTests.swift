import AltuneAuthTesting
import AltuneLibrary
import AltuneLibraryTesting
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct LibraryScreenFixturesTests {
    private var feature: LibraryFeature {
        LibraryFeature(
            servers: LibraryScreenFixtures.servers(),
            downloads: FakeLibraryDownloads(),
            clock: ManualWallClock(start: Rig.start),
            newKey: { UUID().uuidString })
    }

    @Test("the fixture library has tracks in every state and every tab has rows")
    func everyTabHasRows() async {
        let model = feature.makeLibraryModel()
        #expect(Set(LibraryScreenFixtures.tracks.map(\.status)) == [.ready, .pending, .failed])

        await model.loadIfNeeded()
        #expect(model.playlists?.items.count == 3)
        model.select(.tracks)
        await model.loadIfNeeded()
        model.stopPolling()
        #expect(model.tracks?.list.items.count == LibraryScreenFixtures.tracks.count)
        model.select(.albums)
        await model.loadIfNeeded()
        #expect(model.albums?.items.count == 3)
        model.select(.artists)
        await model.loadIfNeeded()
        #expect(model.artists?.items.count == 3)
    }

    @Test("every playlist of the fixture opens, and the empty one has no tracks")
    func playlistsOpen() async {
        let playlists = feature.makePlaylistsModel()
        await playlists.list.load()
        for playlist in playlists.list.items {
            let page = feature.makePlaylistDetail(id: playlist.id, playlists: playlists)
            await page.load()
            #expect(page.tracks.count == playlist.trackCount)
        }
    }

    @Test("an album of the fixture lists its own tracks")
    func albumTracks() async {
        let group = feature.makeTrackList(scope: .album(identityKey: "i1"))
        await group.load()
        group.stopPolling()
        #expect(group.list.items.map(\.id) == ["t2", "t3", "t4"])
    }

    @Test("the featuring list and the maintenance actions answer")
    func featuringAndMaintenance() async {
        let featuring = feature.makeFeaturing(
            FeaturedArtist(name: LibraryScreenFixtures.featuredName))
        await featuring.load()
        #expect(!featuring.tracks.isEmpty)

        let maintenance = feature.makeMaintenanceModel()
        await maintenance.backfillFeatured()
        #expect(maintenance.backfill == .done("Updated 2 of 5 songs."))
        await maintenance.clearSearchHistory()
        #expect(maintenance.history == .done("Search history cleared."))
    }
}
