import AltuneSearch
import AltuneSearchTesting
import AltuneShared
import AltuneTestSupport
import Testing

@MainActor
@Suite(
    "A heart shows what the server answered before the read after it lands",
    .timeLimit(.minutes(1)))
struct HeartAnswerTests {
    let rig = Rig()
    let hit = Fixture.track("t1")

    private func lists() async -> Int {
        await rig.favorites.log.count(matching: { $0 == .list })
    }

    private func heldRead(
        of rows: RowActions, while act: @escaping @MainActor @Sendable () async -> Void
    ) async throws -> Bool {
        let before = await lists()
        let gate = Gate()
        await rig.favorites.holdNextList(behind: gate)
        let acting = Task { await act() }
        try await rig.favorites.log.waitForCalls(before + 1, matching: { $0 == .list })
        let shown = rows.row(for: hit, at: 0).favorite.isOn
        await gate.open()
        await acting.finished()
        return shown
    }

    @Test("a favourites read that lands while an add is still being sent keeps the heart on")
    func readDuringAddKeepsHeartOn() async throws {
        let rows = rig.rowActions()
        await rows.loadFavorites()
        let gate = Gate()
        await rig.favorites.holdChanges(behind: gate)

        let adding = Task { await rows.toggleFavorite(hit) }
        try await rig.favorites.log.waitForCalls(
            1,
            matching: { call in
                guard case .add = call else { return false }
                return true
            })
        await rows.loadFavorites()
        let during = rows.row(for: hit, at: 0).favorite.isOn
        await gate.open()
        await adding.finished()

        #expect(during)
        #expect(rows.row(for: hit, at: 0).favorite.isOn)
    }

    @Test("an add the server answers full shows the heart off before the read after it")
    func fullAddShowsOff() async throws {
        let rows = rig.rowActions()
        await ended { await rows.loadFavorites() }
        await rig.favorites.fillUp()

        let shown = try await heldRead(of: rows) { [hit] in await rows.toggleFavorite(hit) }

        #expect(!shown)
    }

    @Test("a refused add shows the heart off before the read after it")
    func refusedAddShowsOff() async throws {
        let rows = rig.rowActions()
        await ended { await rows.loadFavorites() }
        await rig.favorites.failChanges(with: .refused(.server))

        let shown = try await heldRead(of: rows) { [hit] in await rows.toggleFavorite(hit) }

        #expect(!shown)
    }

    @Test("a refused heart removal shows the heart on again before the read after it")
    func refusedRemovalShowsOn() async throws {
        let rows = rig.rowActions()
        await ended { await rows.toggleFavorite(hit) }
        await rig.favorites.failChanges(with: .refused(.server))

        let shown = try await heldRead(of: rows) { [hit] in await rows.toggleFavorite(hit) }

        #expect(shown)
    }
}
