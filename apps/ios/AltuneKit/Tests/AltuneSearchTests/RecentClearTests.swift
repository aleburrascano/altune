import AltuneSearch
import AltuneTestSupport
import Testing

@MainActor
@Suite(
    "A recent-searches clear empties the list at once, then reads it again", .timeLimit(.minutes(1))
)
struct RecentClearTests {
    let rig = Rig()

    @Test("a clear shows no searches while it runs, then reads the history again")
    func clearShowsEmptyFirst() async throws {
        let model = rig.searchModel()
        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }
        await model.appear()
        let gate = Gate()
        await rig.search.onClear { await gate.pass() }
        let after = HistoryEntry(query: "justice")
        await rig.search.onHistory { [after] }

        let clearing = Task { await model.recent.clear() }
        try await rig.search.log.waitForCalls(1, matching: { $0 == .clearHistory })

        #expect(model.recent.entries == .loaded([]))

        await gate.open()
        await clearing.finished()

        #expect(model.recent.entries == .loaded([after]))
    }
}
