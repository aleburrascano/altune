import AltuneDownload
import Testing

@MainActor
@Suite("What the stream says about a song is shown and reported", .timeLimit(.minutes(1)))
struct TrackChangesTests {
    private let rig = ServiceRig()

    @Test("a song that ended is reported once, as the server's status says")
    func ended() async {
        await rig.failed()
        await rig.asked(["t1"])
        let end = EndReport.failed(.noMatchFound, AcquisitionStages(searchMilliseconds: 7))

        rig.acquisition.answer("t1", .ended(end))
        await eventually { !rig.ends.values.isEmpty }

        #expect(rig.ends.values == [ServiceRig.Ended(trackID: "t1", end: end)])
        rig.service.disconnect()
    }

    @Test(
        "when the status cannot be read, the song still ends as its event said",
        arguments: [StatusReport.unknown, .missing])
    func endedWithoutStatus(report: StatusReport) async {
        await rig.failed()
        await rig.asked(["t1"])

        rig.acquisition.answer("t1", report)
        await rig.tasksRan()

        let end = EndReport.failed(.storageFailed, AcquisitionStages())
        #expect(rig.ends.values == [ServiceRig.Ended(trackID: "t1", end: end)])
        rig.service.disconnect()
    }

    @Test("late news of an older attempt changes nothing and reports nothing")
    func olderAttempt() async {
        await rig.connected()
        rig.push("track_acquisition_started", attempt: 2)
        rig.push("track_acquisition_failed", attempt: 1)
        rig.push("track_acquisition_started", "t2")
        await eventually { rig.phase("t2") == .finding }

        #expect(rig.phase() == .finding)
        await rig.asked([])
        rig.service.disconnect()
    }

    @Test(
        "a song that still runs, says the server, is not reported as ended",
        arguments: [StatusReport.pending, .replacing])
    func stillRunning(report: StatusReport) async {
        await rig.failed()
        await rig.asked(["t1"])

        rig.acquisition.answer("t1", report)
        await rig.tasksRan()

        #expect(rig.ends.values.isEmpty)
        #expect(rig.stillRunning.values == ["t1"])
        rig.service.disconnect()
    }

    @Test("a status that comes after sign-out reports nothing")
    func afterSignOut() async {
        await rig.failed()
        await rig.asked(["t1"])
        rig.service.disconnect()

        rig.acquisition.answer("t1", .ended(.ready(AcquisitionStages())))
        await rig.tasksRan()

        #expect(rig.ends.values.isEmpty)
    }

    @Test("each change says whether the list shows it, and an event out of date says nothing")
    func reportsWhatIsShown() async {
        await rig.started("t1")
        rig.push("track_acquisition_completed")
        await eventually { rig.phase() == .finishing }
        rig.clock.advance(500)
        rig.push("track_acquisition_completed")
        rig.push("track_acquisition_started")
        rig.push("track_acquisition_started", "t2")
        await eventually { rig.phase("t2") == .finding }

        let live = ServiceRig.StateShown(source: .sse, matches: true)
        #expect(rig.shown.values == [live, live, live])
        rig.service.disconnect()
    }

    @Test("an event out of date does not ask for the status")
    func outOfDateAsksNothing() async {
        await rig.failed()
        rig.service.dismiss("t1")
        rig.push("track_acquisition_failed")
        rig.push("track_acquisition_started", "t2")
        await eventually { rig.phase("t2") == .finding }

        await rig.asked(["t1"])
        #expect(rig.phase() == nil)
        rig.service.disconnect()
    }

    @Test("a finished song tells that its audio was replaced, lingers as done, then leaves")
    func finishes() async {
        await rig.started("t1")
        rig.push("track_acquisition_completed")
        await eventually { rig.phase() == .finishing }
        #expect(rig.replaced.values == ["t1"])

        rig.clock.advance(500)
        #expect(rig.phase() == .done)
        rig.clock.advance(1_200)
        #expect(rig.phase() == nil)
        rig.service.disconnect()
    }

    @Test("a completion that the list drops still tells that the audio was replaced")
    func replacedThoughDropped() async {
        await rig.started("t1")
        rig.push("track_acquisition_completed")
        await eventually { rig.phase() == .finishing }
        rig.clock.advance(1_700)
        rig.push("track_acquisition_completed")
        rig.push("track_acquisition_started", "t2")
        await eventually { rig.phase("t2") == .finding }

        #expect(rig.phase() == nil)
        #expect(rig.replaced.values == ["t1", "t1"])
        rig.service.disconnect()
    }

    @Test("a burst of frames shares one library refresh")
    func refreshIsShared() async {
        await rig.connected()
        rig.push("playlist_created")
        rig.push("track_acquisition_started")
        await eventually { rig.phase() == .finding }
        #expect(rig.refreshes.values.isEmpty)

        rig.clock.advance(300)

        #expect(rig.refreshes.values.count == 1)
        rig.service.disconnect()
    }

    @Test("a frame it does not know changes nothing and is logged")
    func unknownFrame() async {
        await rig.connected()
        rig.push("track_teleported")
        await eventually { !rig.warnings.values.isEmpty }

        #expect(rig.warnings.values == ["ignored an unknown track_teleported frame"])
        #expect(rig.phase() == nil)
        rig.service.disconnect()
    }
}
