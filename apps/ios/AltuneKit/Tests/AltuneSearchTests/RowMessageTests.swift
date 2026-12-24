import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

private let unshownSave =
    "Saved. Couldn't show it yet. The server had a problem. Pull down to refresh."

@MainActor
@Suite("A row says it could not be shown only when its own read failed", .timeLimit(.minutes(1)))
struct RowMessageTests {
    let rig = Rig()

    @Test("a saved row read fine says nothing when another list's read failed")
    func otherReadFailing() async throws {
        let track = Fixture.track("t1")
        let saved = Fixture.track("t1", owned: Fixture.owned(.pending))
        await rig.search.onSearch { _ in Fixture.page([track]) }
        let model = rig.searchModel()
        await model.submit("daft")
        await rig.search.onSearch { _ in Fixture.page([saved]) }
        await rig.search.onUnreleased { _ in .failure(.refused(.server)) }

        await model.rows.save(track)
        model.disappear()

        #expect(model.rows.row(for: saved, at: 0).error == nil)
        #expect(
            await rig.search.log.calls.filter { $0 == .unreleased("daft") }.count == 2)
    }

    @Test("a retried row whose read failed is cleared by a pull that reads it")
    func pullClearsTheMessage() async throws {
        let failed = Fixture.track("t1", owned: Fixture.owned(.failed))
        await rig.search.onSearch { _ in Fixture.page([failed]) }
        let model = rig.searchModel()
        await model.submit("daft")
        await rig.search.onSearch { _ in .failure(.refused(.server)) }
        await model.rows.save(failed)
        let shown = model.rows.row(for: failed, at: 0).error
        await rig.search.onSearch { _ in Fixture.page([failed]) }

        await model.refresh()
        model.disappear()

        #expect(shown == unshownSave)
        #expect(model.rows.row(for: failed, at: 0).error == nil)
    }
}
