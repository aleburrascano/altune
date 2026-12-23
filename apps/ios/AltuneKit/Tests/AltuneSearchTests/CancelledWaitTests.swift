import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

@MainActor
@Suite(
    "A read cancelled while it waits for its turn leaves the screen as it was",
    .timeLimit(.minutes(1)))
struct CancelledWaitTests {
    let rig = Rig()

    @Test("a results reload cancelled in line keeps the loaded results")
    func resultsReload() async throws {
        let page = Fixture.page([Fixture.track("t1")])
        await rig.search.onSearch { _ in page }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let results = try #require(model.results)
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return page
        }

        let pulling = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let reloading = Task { await results.reload() }
        try await eventually { results.view == .loading }
        reloading.cancel()
        await ended(reloading)

        #expect(results.view == .results)
        await gate.open()
        await ended(pulling)
        model.disappear()
    }

    @Test("a recent searches reload cancelled in line keeps the loaded entries")
    func recentReload() async throws {
        let entry = HistoryEntry(query: "daft")
        await rig.search.onHistory { [entry] }
        let model = rig.searchModel()
        await model.refresh()
        let gate = Gate()
        await rig.search.onHistory {
            await gate.pass()
            return [entry]
        }

        let reading = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0 == .history })
        let reloading = Task { await model.recent.reload() }
        try await eventually { model.recent.list == .loading("Loading recent searches…") }
        reloading.cancel()
        await ended(reloading)

        #expect(model.recent.list == .entries([entry]))
        await gate.open()
        await ended(reading)
    }

    @Test("a detail retry cancelled in line keeps the found hit")
    func resolutionRetry() async throws {
        let wanted = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([wanted]) }
        let model = rig.feature.makeTrackDetail(try #require(DetailTarget(hit: wanted)))
        await model.load()
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([wanted])
        }

        let looking = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let retrying = Task { await model.retryLoad() }
        try await eventually { model.resolution.phase == .loading }
        retrying.cancel()
        await ended(retrying)

        #expect(model.resolution.phase == .ready(wanted))
        await gate.open()
        await ended(looking)
    }

    @Test("a favourites load cancelled in line keeps the loaded list")
    func favouritesLoad() async throws {
        await rig.favorites.holding([
            FakeFavoritesServer.entry(
                FavoriteRef(
                    kind: .other, title: "A", subtitle: nil, imageURL: nil, source: nil,
                    section: .track))
        ])
        let model = rig.feature.makeFavoritesModel()
        await ended { await model.load() }
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)

        let pulling = Task { await model.refresh() }
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })
        let loading = Task { await model.load() }
        try await eventually { model.state.value == nil }
        loading.cancel()
        await ended(loading)

        #expect(model.state.value?.groups.flatMap(\.entries).map(\.title) == ["A"])
        await gate.open()
        await ended(pulling)
    }

    @Test("a favourites read for the hearts cancelled in line keeps the list failure shown")
    func heartsListFailure() async throws {
        let feature = rig.feature
        let favourites = feature.makeFavoritesModel()
        let rows = feature.makeSearchModel().rows
        await rig.favorites.failList(with: .refused(.server))
        await rows.loadFavorites()
        let shown = try #require(rows.listFailure)
        await rig.favorites.failList(with: nil)
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)

        let pulling = Task { await favourites.load() }
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })
        let loading = started { await rows.loadFavorites() }
        loading.cancel()
        await ended(loading)

        #expect(rows.listFailure == shown)
        await gate.open()
        await ended(pulling)
    }
}
