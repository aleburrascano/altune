import AltuneSearch
import Testing

@MainActor
@Suite("An album page shows what its one page read gives", .timeLimit(.minutes(1)))
struct AlbumPageModelTests {
    let rig = Rig()

    @Test("an album page with no tracks says its list is empty")
    func albumPageEmpty() async throws {
        let wanted = Fixture.album("a1")
        await rig.detail.set(albumPage: .success(AlbumPage(album: wanted, tracks: [])))
        let model = rig.feature.makeAlbumDetail(try Rig.target(wanted))

        await model.load()
        model.stopPolling()

        #expect(model.tracksView == .empty)
    }

    @Test("an album page the server fails says why, and a retry reads the page")
    func albumPageFails() async throws {
        let wanted = Fixture.album("a1")
        await rig.detail.set(albumPage: .failure(.refused(.server)))
        let model = rig.feature.makeAlbumDetail(try Rig.target(wanted))
        await model.load()
        try #require(
            model.resolution.phase == .failed("Couldn't load. The server had a problem. Try again.")
        )
        let tracks = [Fixture.track("t1")]
        await rig.detail.set(albumPage: .success(AlbumPage(album: wanted, tracks: tracks)))

        await model.retryLoad()
        model.stopPolling()

        #expect(model.resolution.phase == .ready(wanted))
        #expect(model.tracksView == .items(tracks))
        #expect(await rig.search.log.calls.isEmpty)
    }
}
