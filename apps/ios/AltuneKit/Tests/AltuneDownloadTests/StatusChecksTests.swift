import AltuneDownload
import Testing

@MainActor
@Suite("The server is asked how a song goes", .timeLimit(.minutes(1)))
struct StatusChecksTests {
    nonisolated private static let resync = "id: 90\nevent: resync\ndata: {}\n\n"
    nonisolated private static let unreadable = "id: 91\nevent: x\ndata: {broken\n\n"
    nonisolated private static let nameless =
        "id: 92\nevent: track_acquisition_completed\ndata: {}\n\n"

    private let rig = ServiceRig()
    private var acquisition: FakeAcquisition { rig.acquisition }

    @Test(
        "after lost events each running song is asked about, and the library is read again",
        arguments: [resync, unreadable, nameless])
    func afterLostEvents(lost: String) async {
        await rig.started("t1", "t2")
        rig.clock.advance(300)

        rig.push(text: lost)
        await rig.asked(["t1", "t2"])

        rig.clock.advance(300)
        #expect(rig.refreshes.values.count == 2)
        rig.service.disconnect()
    }

    @Test("at most six questions are open, and every running song is asked about in the end")
    func sixAtOnce() async {
        let trackIDs = (1...8).map { TrackID("t\($0)") }
        await rig.connected()
        for trackID in trackIDs { rig.push("track_acquisition_started", trackID) }
        rig.push(text: Self.resync)

        await rig.asked(Array(trackIDs.prefix(6)))
        for trackID in trackIDs.prefix(6) { acquisition.answer(trackID, .pending) }
        await rig.asked(trackIDs)
        rig.service.disconnect()
    }

    @Test("a song that has just ended is asked about before those that wait")
    func endedFirst() async {
        let trackIDs = (1...8).map { TrackID("t\($0)") }
        await rig.connected()
        for trackID in trackIDs { rig.push("track_acquisition_started", trackID) }
        rig.push(text: Self.resync)
        await rig.asked(Array(trackIDs.prefix(6)))

        rig.push("track_acquisition_completed", "t8")
        await eventually { rig.phase("t8") == .finishing }
        acquisition.answer("t1", .pending)

        await rig.asked(trackIDs.prefix(6) + ["t8"])
        rig.service.disconnect()
    }

    @Test("at most 256 ended songs wait, and the oldest one ends as its event said")
    func endedLimit() async {
        await rig.connected()
        for index in 0..<263 {
            rig.push("track_acquisition_failed", TrackID("t\(index)"))
        }

        await eventually { !rig.ends.values.isEmpty }

        let end = EndReport.failed(.storageFailed, AcquisitionStages())
        #expect(rig.ends.values == [ServiceRig.Ended(trackID: "t6", end: end)])
        #expect(acquisition.asked.count == 6)
        rig.service.disconnect()
    }

    @Test("after an error a song is asked about every 10 seconds, until one answer comes")
    func asksAgain() async {
        await rig.started("t1")
        rig.push(text: Self.resync)
        await rig.asked(["t1"])

        acquisition.answer("t1", .unknown)
        await rig.tasksRan()
        rig.clock.advance(9_999)
        await rig.asked(["t1"])
        rig.clock.advance(1)
        await rig.asked(["t1", "t1"])

        acquisition.answer("t1", .pending)
        await rig.tasksRan()
        rig.clock.advance(30_000)
        await rig.asked(["t1", "t1"])
        rig.service.disconnect()
    }

    @Test("while a replace runs, says the server, the song is asked about again until it ended")
    func replaceStillRuns() async {
        await rig.started("t1")
        rig.push(text: Self.resync)
        await rig.asked(["t1"])

        for questions in 2...3 {
            acquisition.answer("t1", .replacing)
            await rig.tasksRan()
            #expect(rig.phase() == .finding)
            rig.clock.advance(10_000)
            await rig.asked(Array(repeating: "t1", count: questions))
        }

        acquisition.answer("t1", .ended(.ready(AcquisitionStages())))
        await eventually { rig.phase() == .finishing }
        rig.service.disconnect()
    }

    @Test("an answer about an older attempt neither ends the song nor reports an end")
    func olderAttempt() async {
        await rig.connected()
        rig.push("track_acquisition_started", attempt: 2)
        await eventually { rig.phase() == .finding }
        rig.push(text: Self.resync)
        await rig.asked(["t1"])

        acquisition.answer("t1", .ended(.ready(AcquisitionStages()), attempt: Attempt(1)))
        await rig.tasksRan()

        #expect(rig.phase() == .finding)
        #expect(rig.ends.values.isEmpty)
        rig.service.disconnect()
    }

    @Test("events that are lost again within 10 seconds wait for the next round")
    func lostAgain() async {
        await rig.started("t1")
        rig.push(text: Self.resync)
        await rig.asked(["t1"])
        acquisition.answer("t1", .pending)

        rig.push(text: Self.resync + Self.unreadable)
        await rig.asked(["t1"])
        rig.clock.advance(10_000)

        await rig.asked(["t1", "t1"])
        rig.service.disconnect()
    }

    @Test("an answer does not count when the song moved on since the question, and is asked again")
    func movedOn() async {
        await rig.started("t1")
        rig.service.pause()
        rig.service.resume()
        await rig.asked(["t1"])

        await eventually { rig.opener.streams.count == 2 }
        rig.push("track_acquisition_progress")
        await eventually { rig.phase() == .downloading }
        acquisition.answer("t1", .ended(.failed(.noMatchFound, AcquisitionStages())))
        await rig.asked(["t1", "t1"])
        #expect(rig.phase() == .downloading)

        acquisition.answer("t1", .ended(.ready(AcquisitionStages())))
        await eventually { rig.phase() == .finishing }
        rig.service.disconnect()
    }

    @Test("a song whose retry waits while events are lost is asked about once it runs")
    func lostDuringRetry() async {
        await rig.failed()
        await rig.asked(["t1"])
        let retry = Task { await rig.service.retry("t1") }
        await eventually { acquisition.retried == ["t1"] }
        rig.push(text: Self.resync)
        rig.push("track_acquisition_started", "t2")
        await eventually { rig.phase("t2") == .finding }

        acquisition.answerOldestRetry(.started)
        _ = await retry.value

        await rig.asked(["t1", "t1"])
        rig.service.disconnect()
    }

    @Test("in the background no song is asked about, and back in front each running one is")
    func background() async {
        await rig.started("t1")
        rig.push(text: Self.resync)
        await rig.asked(["t1"])
        rig.service.pause()

        acquisition.answer("t1", .unknown)
        await rig.tasksRan()
        rig.clock.advance(30_000)
        await rig.asked(["t1"])

        rig.service.resume()
        await rig.asked(["t1", "t1"])
        rig.service.disconnect()
    }

    @Test("a finish that a question finds counts as one the stream sends")
    func findsFinish() async {
        await rig.started("t1")
        rig.clock.advance(300)
        rig.service.pause()
        rig.service.resume()
        await rig.asked(["t1"])
        rig.clock.advance(300)
        let end = EndReport.ready(AcquisitionStages(searchMilliseconds: 7))

        acquisition.answer("t1", .ended(end))
        await eventually { rig.phase() == .finishing }

        #expect(rig.replaced.values == ["t1"])
        #expect(rig.ends.values == [ServiceRig.Ended(trackID: "t1", end: end)])
        #expect(rig.shown.values.last == ServiceRig.StateShown(source: .poll, matches: true))
        rig.clock.advance(300)
        #expect(rig.refreshes.values.count == 3)
        rig.service.disconnect()
    }

    @Test("a song the server no longer knows leaves the list")
    func missing() async {
        await rig.started("t1")
        rig.service.pause()
        rig.service.resume()
        await rig.asked(["t1"])

        acquisition.answer("t1", .missing)

        await eventually { rig.phase() == nil }
        rig.service.disconnect()
    }

    @Test("an answer that comes after sign-out changes nothing for the next account")
    func afterSignOut() async {
        await rig.started("t1")
        rig.service.pause()
        rig.service.resume()
        await rig.asked(["t1"])
        rig.service.disconnect()
        rig.service.connect()
        await eventually { rig.opener.streams.count == 3 }
        rig.push("track_acquisition_started")
        await eventually { rig.phase() == .finding }

        acquisition.answer("t1", .ended(.ready(AcquisitionStages())))
        await rig.tasksRan()

        #expect(rig.phase() == .finding)
        #expect(rig.ends.values.isEmpty)
        rig.service.disconnect()
    }
}
