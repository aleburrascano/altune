import AltuneSearch
import AltuneShared
import AltuneTestSupport
import Foundation
import Testing

@MainActor
@Suite("A detail page keeps what it showed while it loads again", .timeLimit(.minutes(1)))
struct DetailPageStateTests {
    let rig = Rig()

    private func target(_ hit: Hit) throws -> DetailTarget {
        try #require(DetailTarget(hit: hit))
    }

    private func answer(with hits: [Hit]) async {
        await rig.search.onSearch { _ in Fixture.page(hits) }
    }

    @Test("an album or artist page that could not be found is found and loaded on retry")
    func albumAndArtistRetryLoad() async throws {
        let album = Fixture.album("a1")
        let artist = Fixture.artist("r1")
        let track = Fixture.track("t1")
        let leak = UnreleasedHit(identityKey: "leak", title: "Leak")
        await rig.detail.set(albumTracks: .success(HitList(items: [track])))
        await rig.detail.set(unreleased: .success(UnreleasedList(items: [leak], isPending: false)))
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        let albumPage = rig.feature.makeAlbumDetail(try target(album))
        let artistPage = rig.feature.makeArtistDetail(try target(artist))
        await albumPage.load()
        await artistPage.load()

        await rig.search.onSearch { request in
            Fixture.page([request.query.contains("Artist") ? artist : album])
        }
        await albumPage.retryLoad()
        await artistPage.retryLoad()
        albumPage.stopPolling()

        #expect(albumPage.resolution.phase == .ready(album))
        #expect(albumPage.tracksView == .items([track]))
        #expect(artistPage.resolution.phase == .ready(artist))
        #expect(artistPage.unreleasedRailState == .shown)
    }

    @Test("a track page shows loading for its hit and its related tracks until the hit is found")
    func trackPageLoading() async throws {
        let wanted = Fixture.track("t1")
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([wanted])
        }
        let model = rig.feature.makeTrackDetail(try target(wanted))

        let loading = Task { await model.load() }
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })

        #expect(model.resolution.phase == .loading)
        #expect(model.relatedView == .loading)
        await gate.open()
        await loading.finished()
        #expect(model.resolution.phase == .ready(wanted))
        #expect(model.relatedView == .empty)
    }

    @Test("an album page shows its tracks as loading until the album is found")
    func albumPageLoading() async throws {
        let album = Fixture.album("a1")
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([album])
        }
        let model = rig.feature.makeAlbumDetail(try target(album))

        let loading = Task { await model.load() }
        try await rig.search.log.waitForCalls(1, matching: { $0.isSearch })

        #expect(model.resolution.phase == .loading)
        #expect(model.tracksView == .loading)
        await gate.open()
        await loading.finished()
        #expect(model.tracksView == .empty)
    }

    @Test(
        "an album whose tracks are empty or cannot be loaded says so",
        arguments: [
            (Result<HitList, RequestFailure>.success(HitList(items: [])), ListView.empty),
            (
                .failure(.refused(.server)),
                .error("Couldn't load. The server had a problem. Try again.")
            ),
        ]
    )
    func albumTracksEmptyOrFailed(
        reply: Result<HitList, RequestFailure>, view: ListView
    ) async throws {
        let album = Fixture.album("a1")
        await answer(with: [album])
        await rig.detail.set(albumTracks: reply)
        let model = rig.feature.makeAlbumDetail(try target(album))

        await model.load()

        #expect(model.tracksView == view)
        #expect(model.resolution.phase == .ready(album))
    }

    @Test(
        "the artist's unreleased rail shows the first 20 at most and counts them all",
        arguments: [20, 21] + Seeded.numbers(seed: 4481, count: 30, in: 0...60)
    )
    func unreleasedRailLimit(sent: Int) async throws {
        let shown = min(sent, 20)
        let artist = Fixture.artist("r1")
        await answer(with: [artist])
        let leaks = (0..<sent).map { UnreleasedHit(identityKey: "leak-\($0)", title: "Leak \($0)") }
        await rig.detail.set(unreleased: .success(UnreleasedList(items: leaks, isPending: false)))
        let model = rig.feature.makeArtistDetail(try target(artist))

        await model.load()

        #expect(model.unreleasedRail.map(\.id) == (0..<shown).map { IdentityKey("leak-\($0)") })
        #expect(model.unreleasedTotal == sent)
    }

    @Test("an artist whose source does not serve unreleased songs shows the rail as unavailable")
    func unreleasedUnserved() async throws {
        let artist = Fixture.artist("r1")
        await answer(with: [artist])
        await rig.detail.set(unreleased: .success(.unserved))
        let model = rig.feature.makeArtistDetail(try target(artist))

        await model.load()

        #expect(model.unreleasedRailState == .unavailable)
        #expect(model.unreleasedRail.isEmpty)
    }

    @Test("a page whose hit cannot be read again keeps showing the hit it found")
    func refreshFailureKeepsTheHit() async throws {
        let wanted = Fixture.track("t1")
        await answer(with: [wanted])
        let model = rig.feature.makeTrackDetail(try target(wanted))
        await model.load()
        await rig.search.onSearch { _ in .failure(.timedOut) }

        await model.refresh()

        #expect(model.resolution.phase == .ready(wanted))
    }

    @Test("a page whose hit falls out of a later lookup keeps showing the hit it found")
    func refreshThatLosesTheHitKeepsIt() async throws {
        let wanted = Fixture.track("t1")
        await answer(with: [wanted])
        let model = rig.feature.makeTrackDetail(try target(wanted))
        await model.load()
        await answer(with: [Fixture.track("t2")])

        await model.refresh()

        #expect(model.resolution.phase == .ready(wanted))
    }
}

extension DetailPageStateTests {
    @Test("an album whose tracks cannot be read again keeps the tracks it showed")
    func failedRefreshKeepsTheTracks() async throws {
        let album = Fixture.album("a1")
        let tracks = [Fixture.track("t1")]
        await answer(with: [album])
        await rig.detail.set(albumTracks: .success(HitList(items: tracks)))
        let model = rig.feature.makeAlbumDetail(try target(album))
        await model.load()
        await rig.detail.set(albumTracks: .failure(.timedOut))

        await model.refresh()

        #expect(model.tracksView == .items(tracks))
    }
}
