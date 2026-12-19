import AltuneSearch
import AltuneShared
import AltuneStrings
import Testing

@Suite("A failed save says whether it was a retry, and an added row is guarded on a list")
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
}
