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

    private var feature: SearchFeature {
        SearchFeature(
            servers: SearchServers(
                catalog: CatalogServers(search: rig.search, detail: rig.detail),
                collection: CollectionServers(favorites: rig.favorites, library: rig.library)),
            device: SearchDevice(playback: rig.playback, clock: rig.clock),
            reporting: SearchReporting(signals: seen.signals, makeEventID: { Rig.eventID }))
    }

    private func count(_ work: SearchWork) -> Int {
        seen.reports.filter { $0 == work }.count
    }

    private static let entry = FakeFavoritesServer.entry(
        FavoriteRef(
            kind: .other, title: "A", subtitle: nil, imageURL: nil, source: nil, section: .track))

    @Test("a first favourites read that fails shows the failure and reports nothing")
    func favouritesFirstReadFails() async {
        await rig.favorites.failList(with: .offline)
        let model = feature.makeFavoritesModel()

        await ended { await model.load() }

        #expect(model.state == .failed(.offline))
        #expect(count(.readFavorites) == 0)
    }

    @Test("a favourites read that fails while the list is shown keeps it and reports once")
    func favouritesReadFailsWhileShown() async {
        await rig.favorites.holding([Self.entry])
        let model = feature.makeFavoritesModel()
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
        let model = feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))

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
        let model = feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))
        await ended { await model.load() }
        await rig.search.onSearch { _ in .failure(.offline) }

        await ended { await model.refresh() }

        #expect(model.resolution.phase == .ready(hit))
        #expect(count(.refreshHit) == 1)
    }

    @Test("a first read of a page's related songs that fails reports nothing")
    func loaderFirstReadFails() async throws {
        let hit = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        await rig.detail.set(related: .failure(.offline))
        let model = feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))

        await ended { await model.load() }

        #expect(model.related.view == .error("Couldn't load. You seem to be offline. Try again."))
        #expect(count(.refreshRelated) == 0)
    }

    @Test("a first results page that fails shows the failure and reports nothing")
    func firstPageFails() async throws {
        await rig.search.onSearch { _ in .failure(.offline) }
        let model = feature.makeSearchModel()

        await ended { await model.submit("daft punk") }

        #expect(
            try #require(model.results).view
                == .error("Couldn't search. You seem to be offline. Try again."))
        #expect(count(.refreshResults) == 0)
    }

    @Test("a reload that fails after a look again showed the results keeps them and reports once")
    func firstPageFailsOverShownResults() async throws {
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let model = feature.makeSearchModel()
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
