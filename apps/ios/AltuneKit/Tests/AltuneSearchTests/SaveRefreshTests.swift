import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

@MainActor
@Suite("A save reads again only what it changed", .timeLimit(.minutes(1)))
struct SaveRefreshTests {
    let rig = Rig()

    private var offsets: [Int] {
        get async {
            await rig.search.log.calls.compactMap { call -> Int? in
                if case .search(let request) = call { return request.offset }
                return nil
            }
        }
    }

    @Test("a save asks again only for the results page that holds the saved hit")
    func saveRefreshesItsPage() async throws {
        let first = Fixture.page([Fixture.track("t1")], hasMore: true)
        let second = Fixture.page([Fixture.track("t2")], offset: 1)
        await rig.search.onSearch { $0.offset == 0 ? first : second }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        await results.loadMore()

        await model.rows.save(Fixture.track("t2"))
        results.stopPolling()

        #expect(await offsets == [0, 1, 1])
    }

    @Test("a save that ends while a look again runs is shown once that look ends")
    func saveDuringLookAgain() async throws {
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        let gate = Gate()
        await rig.search.onSearch { _ in
            await gate.pass()
            return Fixture.page([saved])
        }

        let looking = Task { await results.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let saving = Task { await model.rows.save(Fixture.track("t1")) }
        try await rig.library.log.waitForCalls(1)
        await gate.open()
        await looking.finished()
        await saving.finished()
        results.stopPolling()

        #expect(await offsets == [0, 0, 0])
        #expect(results.hits == [saved])
    }

    @Test("an unreleased song saved from the results is read again, so it shows as saving")
    func unreleasedReadAgainAfterSave() async throws {
        let leak = UnreleasedHit(
            identityKey: "leak", title: "Leak", artistName: "Daft Punk",
            audioLinks: [Fixture.source("leak")])
        let owned = UnreleasedHit(
            identityKey: "leak", title: "Leak", artistName: "Daft Punk",
            audioLinks: [Fixture.source("leak")], ownership: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await rig.search.onUnreleased { _ in [leak] }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        await rig.search.onUnreleased { _ in [owned] }

        await model.rows.save(model.rows.unreleasedRow(leak).saveHit)
        results.stopPolling()

        #expect(results.unreleasedView(isPreview: false) == .rows([owned]))
        #expect(model.rows.unreleasedRow(owned).card == .saving)
    }

    @Test("an unreleased list that cannot be read again is reported as its own work")
    func unreleasedRefreshReported() async throws {
        let seen = Seen()
        let feature = SearchFeature(
            servers: SearchServers(
                search: rig.search, detail: rig.detail, favorites: rig.favorites,
                library: rig.library),
            playback: rig.playback, clock: rig.clock,
            signals: seen.signals,
            makeEventID: { Rig.eventID })
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await rig.search.onUnreleased { _ in [] }
        let model = feature.makeSearchModel()
        await model.submit("daft")
        await rig.search.onUnreleased { _ in .failure(.timedOut) }

        await model.rows.save(Fixture.track("t1"))
        model.results?.stopPolling()

        #expect(seen.reports == [.refreshResultsUnreleased])
    }
}
