import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite("Recent searches say loading, failed or how to start, or list the searches")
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
}
