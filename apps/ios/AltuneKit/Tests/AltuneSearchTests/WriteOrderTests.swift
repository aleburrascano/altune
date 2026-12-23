import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

private let unshownSave =
    "Saved. Couldn't show it yet. The server had a problem. Pull down to refresh."

private actor Counter {
    private var made = 0

    func next() -> Int {
        made += 1
        return made
    }
}

private func isSearch(_ call: FakeSearchServer.Call) -> Bool {
    if case .search = call { return true }
    return false
}

@MainActor
@Suite("A read asked before a write lands does not undo it", .timeLimit(.minutes(1)))
struct WriteOrderTests {
    let rig = Rig()

    @Test("a pull asked before an add keeps the add guarded when the add's own read fails")
    func staleReadKeepsTheGuard() async throws {
        let track = Fixture.track("t1")
        await rig.search.onSearch { _ in Fixture.page([track]) }
        let model = rig.searchModel()
        await model.submit("daft")
        let gate = Gate()
        let counter = Counter()
        await rig.search.onSearch { _ in
            guard await counter.next() == 1 else { return .failure(.refused(.server)) }
            await gate.pass()
            return .success(Fixture.page([track]))
        }

        let pulling = Task { await model.refresh() }
        try await rig.search.log.waitForCalls(2, matching: isSearch)
        let saving = Task { await model.rows.save(track) }
        try await rig.library.log.waitForCalls(1)
        await gate.open()
        await pulling.finished()
        await saving.finished()
        model.disappear()

        #expect(model.rows.row(for: track, at: 0).save?.state == .saving)
        #expect(model.rows.row(for: track, at: 0).error == unshownSave)
    }

    @Test("a favourites list asked before a toggle does not undo the toggle")
    func staleListKeepsTheFavourite() async throws {
        let rows = rig.rowActions()
        let hit = Fixture.track("t1")
        await rows.loadFavorites()
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)

        let reading = Task { await rows.loadFavorites() }
        try await rig.favorites.log.waitForCalls(2, matching: { $0 == .list })
        await rig.favorites.failList(with: .refused(.server))
        let toggling = Task { await rows.toggleFavorite(hit) }
        try await rig.favorites.log.waitForCalls(
            1,
            matching: {
                if case .add = $0 { return true }
                return false
            })
        await gate.open()
        await reading.finished()
        await toggling.finished()

        #expect(rows.row(for: hit, at: 0).favorite.isOn)
    }
}
