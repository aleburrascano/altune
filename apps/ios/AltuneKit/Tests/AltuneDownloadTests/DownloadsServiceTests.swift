import AltuneDownload
import Testing

@MainActor
@Suite("One sign-in follows its downloads", .timeLimit(.minutes(1)))
struct DownloadsServiceTests {
    private let rig = ServiceRig()
    private var service: DownloadsService { rig.service }

    @Test("in the background the rows stay, and back in front the stream goes on from the last one")
    func pauseAndResume() async {
        await rig.started("t1")
        rig.clock.advance(300)

        service.pause()
        #expect(rig.phase() == .finding)
        service.resume()
        await eventually { rig.opener.streams.count == 2 }

        #expect(rig.opener.requests.map(\.lastEventID) == ["", "1"])
        #expect(rig.phase() == .finding)
        await rig.asked(["t1"])
        rig.clock.advance(300)
        #expect(rig.refreshes.values.count == 2)
        service.disconnect()
    }

    @Test("a resume before the first connect connects, and one that was never paused does nothing")
    func resumeWithoutPause() async {
        service.resume()
        await eventually { rig.opener.streams.count == 1 }
        service.resume()
        await rig.tasksRan()

        #expect(rig.opener.requests.map(\.lastEventID) == [""])
        service.disconnect()
    }

    @Test("sign-out clears the rows, every timer and the stream")
    func disconnect() async {
        await rig.started("t1")
        rig.push("track_acquisition_completed")
        await eventually { rig.phase() == .finishing }

        service.disconnect()

        #expect(service.state.items.isEmpty)
        #expect(rig.clock.pending == 0)
        rig.push("track_acquisition_started")
        await rig.tasksRan()
        #expect(rig.phase() == nil)
    }

    @Test("a connection that is lost shows after 3 seconds, while a song runs, until it is back")
    func interrupted() async {
        await rig.started("t1")
        rig.opener.end()
        await rig.tasksRan()
        rig.clock.advance(1_000)
        await eventually { rig.opener.streams.count == 2 }
        rig.opener.end(1)
        await rig.tasksRan()
        rig.clock.advance(1_999)
        #expect(!service.state.isInterrupted)

        rig.clock.advance(1)
        #expect(service.state.isInterrupted)
        await eventually { rig.opener.streams.count == 3 }
        rig.push(text: ": hi\n\n")
        await eventually("the notice stays after the stream is back") {
            !service.state.isInterrupted
        }
        service.disconnect()
    }

    @Test("back in front, a server that does not answer shows as interrupted after 3 seconds")
    func interruptedAfterResume() async {
        await rig.started("t1")
        service.pause()
        service.resume()

        rig.clock.advance(2_999)
        #expect(!service.state.isInterrupted)
        rig.clock.advance(1)

        #expect(service.state.isInterrupted)
        service.disconnect()
    }

    @Test("a failed song stays until it is dismissed")
    func dismiss() async {
        await rig.failed()
        rig.clock.advance(30_000)
        #expect(rig.phase() == .failed)

        service.dismiss("t1")

        #expect(rig.phase() == nil)
        service.disconnect()
    }

    @Test("two failed songs can be cleared at once, without the one whose retry waits")
    func clearFailed() async {
        await rig.failed()
        #expect(!service.state.offersClearFailed)
        rig.push("track_acquisition_failed", "t2")
        await eventually { service.state.offersClearFailed }
        let retry = Task { await service.retry("t1") }
        await eventually { rig.acquisition.retried == ["t1"] }
        #expect(!service.state.offersClearFailed)

        service.clearFailed()

        #expect(service.state.items.map(\.trackID) == ["t1"])
        rig.acquisition.answerOldestRetry(.started)
        _ = await retry.value
        service.disconnect()
    }
}
