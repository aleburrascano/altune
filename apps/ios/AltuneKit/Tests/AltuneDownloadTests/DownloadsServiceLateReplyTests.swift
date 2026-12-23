import AltuneDownload
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct DownloadsServiceLateReplyTests {
    private let opener = FakeOpener()
    private let clock = ManualScheduler()
    private let acquisition = FakeAcquisition()
    private let libraryRefreshes = Recorder<Int>()
    private let service: DownloadsService

    init() {
        let libraryRefreshes = libraryRefreshes
        service = DownloadsService(
            DownloadsService.Dependencies(
                stream: EventStream.Dependencies(
                    opener: opener, scheduler: clock, random: { 0 },
                    now: { Date(timeIntervalSince1970: 0) }),
                acquisition: acquisition,
                onLibraryChanged: { libraryRefreshes.add(1) },
                onAudioReplaced: { _ in }
            )
        )
    }

    private var entry: DownloadEntry? { service.store.state.lifecycle.entries["t1"] }
    private var phase: Phase? { entry?.phase }

    private func failed() async {
        service.connect()
        await eventually { opener.streams.count == 1 }
        opener.push(
            frameText(id: "1", event: "track_acquisition_failed", json: #"{"track_id":"t1"}"#))
        await eventually { phase == .failed }
    }

    @Test(
        "a live event that beats the accepted reply keeps the row where it put it",
        arguments: [
            ("track_acquisition_failed", Phase.failed),
            ("track_acquisition_completed", Phase.finishing),
        ])
    func liveEventBeatsReply(event: String, expected: Phase) async {
        await failed()

        let outcome = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }
        opener.push(
            frameText(id: "2", event: event, json: #"{"track_id":"t1"}"#)
                + frameText(
                    id: "3", event: "track_acquisition_started", json: #"{"track_id":"t2"}"#))
        await eventually { service.store.state.lifecycle.entries["t2"] != nil }
        acquisition.answer(.started)

        #expect(await outcome.value == .started)
        #expect(phase == expected)
        service.disconnect()
    }

    @Test("a row stays while its retry waits, and after a late refusal")
    func lateRefusal() async {
        await failed()

        let outcome = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }
        clock.advance(15_000)
        #expect(phase == .retrying)
        acquisition.answer(.refused(.timeout))

        #expect(await outcome.value == .refused(.timeout))
        clock.advance(60_000)
        #expect(phase == .failed)
        service.disconnect()
    }

    @Test(
        "a dismissed row does not come back when its retry is answered later",
        arguments: [RetryOutcome.started, .refused(.timeout)])
    func answerAfterDismiss(_ answer: RetryOutcome) async {
        await failed()
        let outcome = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }

        service.dismiss(trackID: "t1")
        #expect(phase == nil)
        acquisition.answer(answer)

        #expect(await outcome.value == answer)
        #expect(phase == nil)
        service.disconnect()
    }

    @Test("a refusal stays with its row until the song fails again")
    func refusalUntilNextFailure() async {
        await failed()
        let outcome = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }
        acquisition.answer(.refused(.notFound))
        _ = await outcome.value
        #expect(entry?.refusal == .notFound)
        #expect(entry?.offersRetry == false)

        opener.push(
            frameText(id: "2", event: "track_acquisition_failed", json: #"{"track_id":"t1"}"#))
        await eventually { entry?.refusal == nil }

        #expect(entry?.offersRetry == true)
        service.disconnect()
    }

    @Test(
        "the library is read again after a refusal only when the song is no longer in it",
        arguments: [(RetryRefusal.notFound, 1), (.paused, 0)])
    func libraryAfterRefusal(refusal: RetryRefusal, reads: Int) async {
        await failed()
        clock.advance(300)
        let before = libraryRefreshes.values.count
        let outcome = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }

        acquisition.answer(.refused(refusal))
        _ = await outcome.value
        clock.advance(300)

        #expect(libraryRefreshes.values.count - before == reads)
        service.disconnect()
    }

    @Test("clearing the failed songs leaves the one whose retry waits")
    func clearFailed() async {
        await failed()
        opener.push(
            frameText(id: "2", event: "track_acquisition_failed", json: #"{"track_id":"t2"}"#))
        await eventually { service.store.state.lifecycle.entries["t2"]?.phase == .failed }
        let outcome = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }

        service.clearFailed()

        #expect(service.store.state.lifecycle.items.map(\.trackID) == ["t1"])
        acquisition.answer(.started)
        _ = await outcome.value
        #expect(phase == .finding)
        service.disconnect()
    }

    @Test("the failed songs can be cleared from two up, without the one whose retry waits")
    func canClearFailed() async {
        await failed()
        #expect(!service.store.state.lifecycle.canClearFailed)

        opener.push(
            frameText(id: "2", event: "track_acquisition_failed", json: #"{"track_id":"t2"}"#))
        await eventually { service.store.state.lifecycle.canClearFailed }
        let outcome = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }

        #expect(!service.store.state.lifecycle.canClearFailed)
        acquisition.answer(.refused(.timeout))
        _ = await outcome.value
        #expect(service.store.state.lifecycle.canClearFailed)
        service.disconnect()
    }
}
