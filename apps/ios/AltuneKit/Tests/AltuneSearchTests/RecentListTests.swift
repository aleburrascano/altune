import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite(
    "Recent searches say loading, failed or how to start, or list the searches",
    .timeLimit(.minutes(1)))
struct RecentListTests {
    @Test("loading and a failure are worded, no searches invite a first one")
    func states() {
        let entry = HistoryEntry(query: "daft")

        #expect(RecentList(.loading) == .loading(Strings.Search.Recent.Loading.status))
        #expect(
            RecentList(.failed(.offline))
                == .failed(Strings.Search.Recent.Load.failed(reason: RequestFailure.offline.reason))
        )
        #expect(RecentList(.loaded([])) == .start)
        #expect(RecentList(.loaded([entry])) == .entries([entry]))
    }

    @Test(
        "clear starts only when not clearing and a list is shown, and a pull with nothing shown loads"
    )
    func clearStartAndPull() {
        let entry = HistoryEntry(query: "daft")
        #expect(Load.loaded([entry]).clearable(isClearing: false) == [entry])
        #expect(Load.loaded([entry]).clearable(isClearing: true) == nil)
        #expect(Load<[HistoryEntry]>.loading.clearable(isClearing: false) == nil)
        #expect(Load<Int>.loaded(1).refreshable == 1)
        #expect(Load<Int>.loading.refreshable == nil)
        #expect(Load<Int>.failed(.offline).refreshable == nil)
    }

    @Test("clear shows an empty list first and puts the old one back when it fails")
    func historyClearing() {
        let entry = HistoryEntry(query: "daft")
        let clearing = HistoryClearing(before: [entry])
        #expect(clearing.shownFirst == .loaded([]))
        #expect(clearing.shownOnFailure == .loaded([entry]))
    }
}
