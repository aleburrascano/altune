import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

@MainActor
@Suite("A saved hit on its own page waits for the page to read it again", .timeLimit(.minutes(1)))
struct DetailRowReadTests {
    let rig = Rig()

    @Test("a saved hit whose read failed stops saving once a later lookup on its page shows it")
    func lookupReadsTheSavedHit() async throws {
        let hit = Fixture.track("t1")
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([hit]) }
        await rig.detail.set(related: .success(HitList(items: [])))
        let model = rig.feature.makeTrackDetail(try #require(DetailTarget(hit: hit)))
        await ended { await model.load() }
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        await ended { await model.rows.save(hit) }
        let savingBefore = model.rows.isSaving(hit)
        await rig.search.onSearch { _ in Fixture.page([saved]) }

        await ended { await model.refresh() }
        model.stopPolling()

        #expect(savingBefore)
        #expect(model.resolution.phase == .ready(saved))
        #expect(!model.rows.isSaving(hit))
    }
}
