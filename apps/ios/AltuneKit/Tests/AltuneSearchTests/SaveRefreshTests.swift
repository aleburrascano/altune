import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

@MainActor
@Suite("A save reads again only what it changed", .timeLimit(.minutes(1)))
struct SaveRefreshTests {
    let rig = Rig()

    private let firstPage = FakeSearchServer.Call.search(SearchRequest(query: "daft", limit: 20))

    private var searches: [FakeSearchServer.Call] {
        get async { await rig.search.log.calls.filter(\.isSearch) }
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
        model.disappear()

        let secondPage = FakeSearchServer.Call.search(
            SearchRequest(query: "daft", limit: 20) {
                $0.offset = 1
                $0.searchID = "search-1"
            })
        #expect(await searches == [firstPage, secondPage, secondPage])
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

        let looking = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: { $0.isSearch })
        let saving = Task { await model.rows.save(Fixture.track("t1")) }
        try await rig.library.log.waitForCalls(1)
        await gate.open()
        await looking.finished()
        await saving.finished()
        model.disappear()

        #expect(await searches == [firstPage, firstPage, firstPage])
        #expect(results.plainResults == [saved])
    }

    @Test("an unreleased song saved from the results is read again, so it shows as saving")
    func unreleasedReadAgainAfterSave() async throws {
        let leak = UnreleasedHit(identityKey: "leak", title: "Leak") {
            $0.artistName = "Daft Punk"
            $0.audioLinks = [Fixture.source("leak")]
        }
        let owned = UnreleasedHit(identityKey: "leak", title: "Leak") {
            $0.artistName = "Daft Punk"
            $0.audioLinks = [Fixture.source("leak")]
            $0.ownership = Fixture.owned(.pending)
        }
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await rig.search.onUnreleased { _ in [leak] }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        await rig.search.onUnreleased { _ in [owned] }

        await model.rows.save(model.rows.unreleasedRow(leak).saveHit)
        model.disappear()

        #expect(results.unreleasedList == .rows([owned]))
        #expect(model.rows.unreleasedRow(owned).card == .saving)
    }

    @Test("an unreleased list that cannot be read again is reported as its own work")
    func unreleasedRefreshReported() async throws {
        let seen = Seen()
        let feature = SearchFeature(
            servers: SearchServers(
                catalog: CatalogServers(search: rig.search, detail: rig.detail),
                collection: CollectionServers(favorites: rig.favorites, library: rig.library)),
            device: SearchDevice(playback: rig.playback, clock: rig.clock),
            reporting: SearchReporting(signals: seen.signals, makeEventID: { Rig.eventID }))
        await rig.search.onSearch { _ in Fixture.page([Fixture.track("t1")]) }
        await rig.search.onUnreleased { _ in [] }
        let model = feature.makeSearchModel()
        await model.submit("daft")
        await rig.search.onUnreleased { _ in .failure(.timedOut) }

        await model.rows.save(Fixture.track("t1"))
        model.disappear()

        #expect(seen.reports == [.refreshResultsUnreleased])
    }

    @Test("a saved track shown only in a section of the first page is read again")
    func sectionRowIsReadAgain() async throws {
        let first = Fixture.track("t1")
        let second = Fixture.track("t2")
        let saved = Fixture.track("t2", owned: Fixture.owned(.pending))
        let before = Fixture.page(
            [first], sections: [HitSection(kind: .track, hasMore: false, items: [second])])
        let after = Fixture.page(
            [first], sections: [HitSection(kind: .track, hasMore: false, items: [saved])])
        await rig.search.onSearch { _ in before }
        let model = rig.searchModel()
        await model.submit("daft")
        let results = try #require(model.results)
        await rig.search.onSearch { _ in after }

        await model.rows.save(second)
        model.disappear()

        #expect(results.firstPage?.sections.first?.previewItems == [saved])
        #expect(!model.rows.isSaving(second))
    }
}
