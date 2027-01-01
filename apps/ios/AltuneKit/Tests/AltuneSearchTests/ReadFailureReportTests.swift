import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

@MainActor
@Suite(
    "A failed read is reported only over what it keeps shown, at each read",
    .timeLimit(.minutes(1)))
struct ReadFailureReportTests {
    private let rig = Rig()
    private let seen = Seen()

    private func count(_ work: SearchWork) -> Int {
        seen.reports.filter { $0 == work }.count
    }

    private static let entry = FavoriteFixtures.entry("A", .track)

    @Test("a first favourites read that fails shows the failure and reports nothing")
    func favouritesFirstReadFails() async {
        await rig.favorites.failList(with: .offline)
        let model = rig.feature(signals: seen.signals).makeFavoritesModel()

        await ended { await model.load() }

        #expect(model.state == .failed(.offline))
        #expect(count(.readFavorites) == 0)
    }

    @Test("a favourites read that fails while the list is shown keeps it and reports once")
    func favouritesReadFailsWhileShown() async {
        await rig.favorites.holding([Self.entry])
        let model = rig.feature(signals: seen.signals).makeFavoritesModel()
        await ended { await model.load() }
        await rig.favorites.failList(with: .offline)

        await ended { await model.refresh() }

        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["A"])
        #expect(count(.readFavorites) == 1)
    }

    @Test("a first lookup of a page's hit that fails shows the failure and reports nothing")
    func lookupFirstReadFails() async throws {
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in .failure(.offline) }
        let model = rig.feature(signals: seen.signals).makeTrackDetail(
            try #require(DetailTarget(hit: hit)))

        await ended { await model.load() }

        #expect(
            model.resolution.phase
                == .failed("Couldn't load. You seem to be offline. Try again."))
        #expect(count(.refreshHit) == 0)
    }

    @Test("a lookup that fails while the page's hit is shown keeps it and reports once")
    func lookupFailsWhileShown() async throws {
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        let model = rig.feature(signals: seen.signals).makeTrackDetail(
            try #require(DetailTarget(hit: hit)))
        await ended { await model.load() }
        await rig.search.onSearch { _ in .failure(.offline) }

        await ended { await model.refresh() }

        #expect(model.resolution.phase == .ready(hit))
        #expect(count(.refreshHit) == 1)
    }

    @Test("a first read of an album page that fails shows why and reports nothing")
    func loaderFirstReadFails() async throws {
        let hit = Fixture.album("a1")
        await rig.detail.set(albumPage: .failure(.offline))
        let model = rig.feature(signals: seen.signals).makeAlbumDetail(
            try #require(DetailTarget(hit: hit)))

        await ended { await model.load() }

        #expect(
            model.resolution.phase == .failed("Couldn't load. You seem to be offline. Try again."))
        #expect(count(.refreshHit) == 0)
    }

    @Test("an album page that fails to read again keeps its page and reports the refresh once")
    func albumRefreshFails() async throws {
        let hit = Fixture.album("a1")
        await rig.detail.set(albumPage: .success(AlbumPage(album: hit, tracks: [])))
        let model = rig.feature(signals: seen.signals).makeAlbumDetail(
            try #require(DetailTarget(hit: hit)))
        await ended { await model.load() }
        await rig.detail.set(albumPage: .failure(.offline))

        await ended { await model.refresh() }

        #expect(model.resolution.phase == .ready(hit))
        #expect(count(.refreshHit) == 1)
    }

    @Test("an artist page that fails to read again reports the artist content's refresh once")
    func artistRefreshFails() async throws {
        let hit = Fixture.artist("r1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        let albums = ArtistSection(kind: .albums, items: [Fixture.album("a1")])
        await rig.detail.set(artistPage: .success(.served([albums])))
        let model = rig.feature(signals: seen.signals).makeArtistDetail(
            try #require(DetailTarget(hit: hit)))
        await ended { await model.load() }
        await rig.detail.set(artistPage: .failure(.offline))

        await ended { await model.refresh() }

        #expect(model.sections.map(\.kind) == [.albums])
        #expect(count(.refreshArtistContent) == 1)
        #expect(count(.refreshArtistUnreleased) == 0)
    }

    @Test("a first results page that fails shows the failure and reports nothing")
    func firstPageFails() async throws {
        await rig.search.onSearch { _ in .failure(.offline) }
        let model = rig.feature(signals: seen.signals).makeSearchModel()

        await ended { await model.submit("daft punk") }

        #expect(
            try #require(model.results).view
                == .error("Couldn't search. You seem to be offline. Try again."))
        #expect(count(.refreshResults) == 0)
    }

    @Test("a reload that fails after a look again showed the results keeps them and reports once")
    func firstPageFailsOverShownResults() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let model = rig.feature(signals: seen.signals).makeSearchModel()
        await ended { await model.submit("daft punk") }
        let results = try #require(model.results)
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([Fixture.track("t1")])
        }
        let pulling = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        await rig.search.onSearch { _ in .failure(.offline) }

        let reloading = Task { await results.reload() }
        try await eventually { results.view == .loading }
        await gate.open()
        await ended(pulling)
        await ended(reloading)
        model.disappear()

        #expect(results.plainResults.map(\.title) == ["Song t1"])
        #expect(count(.refreshResults) == 1)
    }
}
