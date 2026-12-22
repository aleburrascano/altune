import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite(
    "A failed save says whether it was a retry, and an added row is guarded on a list",
    .timeLimit(.minutes(1)))
struct SaveFailureTests {
    @Test("a retried download's failure says the retry failed")
    func retryFailed() {
        let failed = Fixture.track("t1", owned: Fixture.owned(.failed))
        let reason = RequestFailure.offline.reason

        #expect(failed.saveFailure(.offline) == Strings.Search.Save.Retry.failed(reason: reason))
        #expect(
            Fixture.track("t2").saveFailure(.offline) == Strings.Search.Save.failed(reason: reason))
        #expect(failed.saveFailure(.cancelled) == nil)
    }

    @Test("an added row is guarded only while a list shows it")
    func guardsAdded() {
        #expect(SaveGuard.guardsAdded(true, showsList: true))
        #expect(!SaveGuard.guardsAdded(true, showsList: false))
        #expect(!SaveGuard.guardsAdded(false, showsList: true))
    }

    @Test(
        "save all guards its added rows only where a list shows them, and a retry shows no busy row"
    )
    func saveAllGuardsAndRetryBusy() {
        let hits = [Fixture.track("t1"), Fixture.track("t2")]
        #expect(SaveGuard.guarded(hits, showsList: true) == hits.map(\.saveKey))
        #expect(SaveGuard.guarded(hits, showsList: false).isEmpty)
        #expect(SaveGuard.showsBusy(Fixture.track("t1")))
        let failed = Fixture.track("t2", owned: Fixture.owned(.failed))
        #expect(SaveGuard.showsBusy(failed) == !failed.isRetry)
    }
}
