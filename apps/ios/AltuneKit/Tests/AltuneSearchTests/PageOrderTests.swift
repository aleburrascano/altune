import AltuneSearch
import AltuneSearchTesting
import AltuneTestSupport
import Testing

@MainActor
@Suite("Results are written by one read at a time", .timeLimit(.minutes(1)))
struct PageOrderTests {
    let rig = Rig()

    @Test("a saved row whose read failed stops saving once a later read of the find shows it")
    func firstPageReadsTheSavedRow() async throws {
        let first = Fixture.track("t1")
        let savedFirst = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([first]) }
        let model = rig.searchModel()
        await ended { await model.submit("daft") }
        let results = try #require(model.results)
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        await ended { await model.rows.save(first) }
        let savingBefore = model.rows.isSaving(first)
        await rig.search.onSearch { _ in Fixture.page([savedFirst]) }

        await ended { await results.reload() }
        model.disappear()

        #expect(savingBefore)
        #expect(results.plainResults == [savedFirst])
        #expect(!model.rows.isSaving(first))
    }
}
