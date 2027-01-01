import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Testing

private let failed = "Couldn't refresh. The server had a problem. Pull down to try again."

@MainActor
@Suite("A pull says what failed, and only a pull that works clears it", .timeLimit(.minutes(1)))
struct RefreshMessageTests {
    let rig = Rig()

    @Test("a results pull whose unreleased read fails says so")
    func resultsUnreleasedFailure() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        await rig.search.onUnreleased { _ in .failure(.refused(.server)) }

        await model.refresh()
        model.disappear()

        #expect(results.refreshFailure == failed)
    }

    @Test("a cancelled refresh leaves a track page's failed pull message as it was")
    func cancelledKeepsTheMessage() async throws {
        let track = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([track]) }
        let model = rig.feature.makeTrackDetail(try Rig.target(track))
        await model.load()
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        await model.refresh()
        await rig.search.onSearch { _ in .failure(.cancelled) }

        await model.refresh()
        model.stopPolling()

        #expect(model.refreshFailure == failed)
    }

    @Test("an artist page shows a failed read even when another read was cancelled")
    func failureOverCancelled() async throws {
        let artist = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        let model = rig.feature.makeArtistDetail(try Rig.target(artist))
        await model.load()
        await rig.search.onSearch { _ in .failure(.cancelled) }
        await rig.detail.set(artistPage: .failure(.refused(.server)))

        await model.refresh()

        #expect(model.refreshFailure == failed)
    }

    @Test("an album pull whose library read fails says so")
    func albumLibraryFailure() async throws {
        let album = Fixture.album("a1")
        await rig.detail.set(
            albumPage: .success(AlbumPage(album: album, tracks: [Fixture.track("t1")])))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))
        await model.load()
        await rig.detail.set(library: .failure(.refused(.server)))

        await model.refresh()
        model.stopPolling()

        #expect(model.refreshFailure == failed)
    }
}
