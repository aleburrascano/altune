import AltuneSearch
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

        #expect(model.recent.entries == .loaded([entry]))
        #expect(
            model.recent.clearFailure
                == "Couldn't clear history. The server took too long to answer. Try again.")
    }
}
