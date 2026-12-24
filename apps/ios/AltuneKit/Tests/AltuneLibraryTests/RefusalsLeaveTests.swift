import AltuneLibrary
import AltuneLibraryTesting
import AltuneShared
import Testing

@Suite("A refused retry leaves with its screen", .timeLimit(.minutes(1)))
@MainActor
struct RefusalsLeaveTests {
    private let rig = Rig()
    private let failed = Fixture.track("a", status: .failed)

    private func refused(_ actions: TrackActions) async {
        await rig.downloads.onRetry { _ in .refused(why: "Gone.") }
        await actions.retry(failed)
        #expect(actions.failure == "Song a: Gone.")
    }

    @Test("the library tab says nothing of it once the person has left and come back")
    func library() async throws {
        await rig.library.onTracks { _, _ in .success(Fixture.page([])) }
        let model = rig.feature.makeLibraryModel()
        model.select(.tracks)
        await model.loadIfNeeded()
        let actions = try #require(model.tracks).actions
        await refused(actions)

        model.disappear()

        #expect(actions.failure == nil)
    }

    @Test("so do the pages of an album or an artist, a playlist and a featured artist")
    func pages() async {
        await rig.library.onTracks { _, _ in .success(Fixture.page([])) }
        let group = rig.feature.makeTrackList(scope: .album(identityKey: "i1"))
        let playlist = rig.feature.makePlaylistDetail(
            id: "p1", playlists: rig.feature.makePlaylistsModel())
        let featuring = rig.feature.makeFeaturing(FeaturedArtist(name: "Ann"))
        await refused(group.actions)
        await refused(playlist.actions)
        await refused(featuring.actions)

        group.disappear()
        playlist.disappear()
        featuring.disappear()

        #expect(group.actions.failure == nil)
        #expect(playlist.actions.failure == nil)
        #expect(featuring.actions.failure == nil)
    }
}
