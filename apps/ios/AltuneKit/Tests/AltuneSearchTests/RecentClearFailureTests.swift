import AltuneSearch
import AltuneTestSupport
import Testing

@MainActor
@Suite("A recent-searches clear that fails leaves the searches shown", .timeLimit(.minutes(1)))
struct RecentClearFailureTests {
    let rig = Rig()

    @Test("a history the server would not clear stays shown when the read after it fails too")
    func clearHistoryFailsThenReadFails() async {
        let model = rig.searchModel()
        let entry = HistoryEntry(query: "daft punk")
        await rig.search.onHistory { [entry] }
        await model.appear()
        await rig.search.onClear { .failure(.timedOut) }
        await rig.search.onHistory { .failure(.offline) }

        await model.recent.clear()

        #expect(model.recent.list == .entries([entry]))
        #expect(
            model.recent.clearFailure
                == "Couldn't clear history. The server took too long to answer. Try again.")
    }

    @Test("a clear that goes through after a refused one takes the old reason away as it starts")
    func clearAfterRefusedClear() async throws {
        let model = rig.searchModel()
        await rig.search.onHistory { [HistoryEntry(query: "daft punk")] }
        await model.appear()
        await rig.search.onClear { .failure(.timedOut) }
        await model.recent.clear()
        try #require(model.recent.clearFailure != nil)
        let gate = Gate()
        await rig.search.onClear { await gate.pass() }
        await rig.search.onHistory { [] }

        let clearing = Task { await model.recent.clear() }
        try await rig.search.log.waitForCalls(2, matching: { $0 == .clearHistory })

        try #require(model.recent.clearFailure == nil)

        await gate.open()
        await clearing.finished()

        #expect(model.recent.clearFailure == nil)
        #expect(model.recent.list == .start)
    }
}
