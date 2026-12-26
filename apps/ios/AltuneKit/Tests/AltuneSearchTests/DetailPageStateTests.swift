import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("A detail page keeps what it showed while it loads again", .timeLimit(.minutes(1)))
struct DetailPageStateTests: SearchModelSuite {
    let rig = Rig()

    @Test("an album or artist page that could not be found is found and loaded on retry")
    func albumAndArtistRetryLoad() async throws {
        let album = Fixture.album("a1")
        let artist = Fixture.artist("r1")
        let track = Fixture.track("t1")
        let leak = UnreleasedHit(identityKey: "leak", title: "Leak")
        await rig.detail.set(albumPage: .failure(.refused(.server)))
        await rig.detail.set(unreleased: .success(UnreleasedList(items: [leak])))
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        let albumPage = rig.feature.makeAlbumDetail(try Rig.target(album))
        let artistPage = rig.feature.makeArtistDetail(try Rig.target(artist))
        await albumPage.load()
        await artistPage.load()

        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: [track])))
        await rig.search.onSearch { _ in Fixture.page([artist]) }
        await albumPage.retryLoad()
        await artistPage.retryLoad()
        albumPage.stopPolling()

        #expect(albumPage.resolution.phase == .ready(album))
        #expect(albumPage.tracksView == .items([track]))
        #expect(artistPage.resolution.phase == .ready(artist))
        #expect(artistPage.unreleasedRailState == .shown)
    }

    @Test("a track page shows loading for its hit until the hit is found")
    func trackPageLoading() async throws {
        let wanted = Fixture.track("t1")
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([wanted])
        }
        let model = rig.feature.makeTrackDetail(try Rig.target(wanted))

        let loading = Task { await model.load() }
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })

        try #require(model.resolution.phase == .loading)
        await gate.open()
        await loading.finished()
        #expect(model.resolution.phase == .ready(wanted))
    }

    @Test("an album page shows its header and tracks as loading until its page is read")
    func albumPageLoading() async throws {
        let album = Fixture.album("a1")
        let track = Fixture.track("t1")
        let gate = Gate()
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: [track])))
        await rig.detail.holdAlbumPage(behind: gate)
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))

        let loading = Task { await model.load() }
        try await rig.detail.log.waitForCalls(1, matching: { $0.isAlbumPage })

        try #require(model.resolution.phase == .loading)
        try #require(model.tracksView == .loading)
        await gate.open()
        await loading.finished()
        model.stopPolling()
        #expect(model.tracksView == .items([track]))
    }

    @Test("the artist's unreleased rail shows the first 20 of 21 and counts all 21")
    func unreleasedRailLimit() async throws {
        let artist = Fixture.artist("r1")
        await answer(with: [artist])
        let leaks = (0..<21).map { UnreleasedHit(identityKey: "leak-\($0)", title: "Leak \($0)") }
        await rig.detail.set(unreleased: .success(UnreleasedList(items: leaks)))
        let model = rig.feature.makeArtistDetail(try Rig.target(artist))

        await model.load()

        #expect(model.unreleasedRail.map(\.id) == (0..<20).map { IdentityKey("leak-\($0)") })
        #expect(model.unreleasedTotal == 21)
    }

    @Test("an artist whose source does not serve unreleased songs shows the rail as unavailable")
    func unreleasedUnserved() async throws {
        let artist = Fixture.artist("r1")
        await answer(with: [artist])
        await rig.detail.set(unreleased: .success(.unserved))
        let model = rig.feature.makeArtistDetail(try Rig.target(artist))

        await model.load()

        #expect(model.unreleasedRailState == .unavailable)
        #expect(model.unreleasedRail.isEmpty)
    }

    @Test("a page whose hit falls out of a later lookup keeps showing the hit it found")
    func refreshThatLosesTheHitKeepsIt() async throws {
        let wanted = Fixture.track("t1")
        await answer(with: [wanted])
        let model = rig.feature.makeTrackDetail(try Rig.target(wanted))
        await model.load()
        await answer(with: [Fixture.track("t2")])

        await model.refresh()

        #expect(model.resolution.phase == .ready(wanted))
    }
}

extension DetailPageStateTests {
    @Test("an album whose page cannot be read again keeps the header and tracks it showed")
    func failedRefreshKeepsTheTracks() async throws {
        let album = Fixture.album("a1")
        let tracks = [Fixture.track("t1")]
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: tracks)))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))
        await model.load()
        await rig.detail.set(albumPage: .failure(.timedOut))

        let failure = await model.refresh()

        #expect(failure == .timedOut)
        #expect(model.resolution.phase == .ready(album))
        #expect(model.tracksView == .items(tracks))
    }

    @Test("an album that is gone on a later read keeps the header and tracks it showed")
    func goneOnRefreshKeepsTheTracks() async throws {
        let album = Fixture.album("a1")
        let tracks = [Fixture.track("t1")]
        await rig.detail.set(albumPage: .success(AlbumPage(album: album, tracks: tracks)))
        let model = rig.feature.makeAlbumDetail(try Rig.target(album))
        await model.load()
        await rig.detail.set(albumPage: .success(nil))

        await model.refresh()

        #expect(model.resolution.phase == .ready(album))
        #expect(model.tracksView == .items(tracks))
    }
}
