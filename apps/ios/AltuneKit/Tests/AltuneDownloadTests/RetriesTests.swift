import AltuneDownload
import Testing

@MainActor
@Suite("A failed song is sent again", .timeLimit(.minutes(1)))
struct RetriesTests {
    private let rig = ServiceRig()
    private var acquisition: FakeAcquisition { rig.acquisition }

    private func retrying() async -> Task<RetryOutcome, Never> {
        await rig.failed()
        rig.clock.advance(300)
        let retry = Task { await rig.service.retry("t1") }
        await eventually { acquisition.retried == ["t1"] }
        return retry
    }

    @Test("an accepted retry goes back to finding, and the library is read again")
    func accepted() async {
        let retry = await retrying()
        #expect(rig.phase() == .retrying)

        acquisition.answerOldestRetry(.started)

        #expect(await retry.value == .started)
        #expect(rig.phase() == .finding)
        rig.clock.advance(300)
        #expect(rig.refreshes.values.count == 2)
        rig.service.disconnect()
    }

    @Test(
        "a refused retry stays failed with its words, and a song that is gone reads the library",
        arguments: [(RetryRefusal.notFound, RetryState.none, 2), (.coolingDown, .offered, 1)])
    func refused(refusal: RetryRefusal, offer: RetryState, reads: Int) async {
        let retry = await retrying()
        rig.clock.advance(15_000)
        #expect(rig.phase() == .retrying)

        acquisition.answerOldestRetry(.refused(refusal))

        #expect(await retry.value == .refused(refusal))
        rig.clock.advance(30_000)
        #expect(rig.phase() == .failed)
        #expect(rig.row()?.refusalText == refusal.text)
        #expect(rig.row()?.retry == offer)
        #expect(rig.refreshes.values.count == reads)
        rig.service.disconnect()
    }

    @Test("a second tap while a retry waits sends nothing and shares its answer")
    func sharesTheAnswer() async {
        let first = await retrying()
        let second = Task { await rig.service.retry("t1") }
        await rig.tasksRan()

        acquisition.answerOldestRetry(.started)

        #expect(await first.value == .started)
        #expect(await second.value == .started)
        #expect(acquisition.retried == ["t1"])
        rig.service.disconnect()
    }

    @Test("once the song has failed again a retry is a new one, and only its own answer counts")
    func newAfterFailure() async {
        let first = await retrying()
        rig.push("track_acquisition_failed")
        await eventually { rig.phase() == .failed }

        let second = Task { await rig.service.retry("t1") }
        await rig.tasksRan()
        #expect(acquisition.retried == ["t1", "t1"])
        acquisition.answerOldestRetry(.refused(.timeout))
        #expect(await first.value == .refused(.timeout))
        #expect(rig.phase() == .retrying)

        acquisition.answerOldestRetry(.started)
        #expect(await second.value == .started)
        #expect(rig.phase() == .finding)
        rig.service.disconnect()
    }

    @Test(
        "a live event that beats the accepted reply keeps the row where it put it",
        arguments: [
            ("track_acquisition_failed", Phase.failed),
            ("track_acquisition_completed", .finishing),
        ])
    func liveEventFirst(event: String, expected: Phase) async {
        let retry = await retrying()
        rig.push(event)
        await eventually { rig.phase() == expected }

        acquisition.answerOldestRetry(.started)

        #expect(await retry.value == .started)
        #expect(rig.phase() == expected)
        rig.service.disconnect()
    }

    @Test(
        "a dismissed row does not come back when its retry is answered later",
        arguments: [RetryOutcome.started, .refused(.timeout)])
    func afterDismiss(outcome: RetryOutcome) async {
        let retry = await retrying()
        rig.service.dismiss("t1")

        acquisition.answerOldestRetry(outcome)

        #expect(await retry.value == outcome)
        #expect(rig.phase() == nil)
        rig.service.disconnect()
    }

    @Test("an answer that comes after sign-out changes nothing")
    func afterSignOut() async {
        let retry = await retrying()
        rig.service.disconnect()

        acquisition.answerOldestRetry(.started)

        #expect(await retry.value == .started)
        #expect(rig.phase() == nil)
        #expect(rig.clock.pending == 0)
    }
}
