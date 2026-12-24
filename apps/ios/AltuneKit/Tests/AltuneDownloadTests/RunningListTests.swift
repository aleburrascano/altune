import AltuneDownload
import Testing

@MainActor
@Suite("The songs that already run when the stream opens", .timeLimit(.minutes(1)))
struct RunningListTests {
    private let rig = ServiceRig()
    private var acquisition: FakeAcquisition { rig.acquisition }

    private func track(_ id: TrackID, at phase: InFlightPhase = .finding) -> ListedTrack {
        ListedTrack(
            id: id, phase: phase, names: TrackNames(title: "Second Wind", artist: "Ada Artist"))
    }

    private func answers(
        _ tracks: [ListedTrack]?, sourceLocation: SourceLocation = #_sourceLocation
    ) async {
        await eventually("no list is asked for", sourceLocation: sourceLocation) {
            acquisition.openLists > 0
        }
        acquisition.answerOldestList(tracks)
        await rig.tasksRan()
    }

    @Test("each one shows with its title and artist, before any live update")
    func shows() async {
        await rig.connected()
        await rig.speaks()

        await answers([track("t1"), track("t2", at: .downloading)])

        #expect(rig.service.state.items.map(\.trackID) == ["t1", "t2"])
        #expect(rig.service.state.items.map(\.phase) == [.finding, .downloading])
        #expect(rig.row()?.names == TrackNames(title: "Second Wind", artist: "Ada Artist"))
        rig.service.disconnect()
    }

    @Test("the app asks only once the stream is open, so no update falls between the two")
    func asksOnceOpen() async {
        await rig.connected()
        await rig.tasksRan()
        #expect(acquisition.listsAsked == 0)

        await rig.speaks()
        rig.push(text: ": hi\n\n")
        await rig.tasksRan()

        #expect(acquisition.listsAsked == 1)
        rig.service.disconnect()
    }

    @Test("the app asks again when the stream is back, and when the app is back in front")
    func asksAgain() async {
        await rig.connected()
        await rig.speaks()
        await rig.comesBack()
        #expect(acquisition.listsAsked == 2)

        rig.service.pause()
        rig.service.resume()
        await eventually { rig.opener.streams.count == 3 }
        await rig.speaks()

        #expect(acquisition.listsAsked == 3)
        rig.service.disconnect()
    }

    @Test("an update that comes while the list is being read is kept")
    func keepsUpdate() async {
        await rig.connected()
        await rig.speaks()
        rig.push("track_acquisition_progress")
        await eventually { rig.phase() == .downloading }

        await answers([track("t1"), track("t2")])

        #expect(rig.phase("t1") == .downloading)
        #expect(rig.phase("t2") == .finding)
        rig.service.disconnect()
    }

    @Test("a song that is deleted while the list is being read does not show")
    func deleted() async {
        await rig.started("t1")
        rig.push("track_deleted")
        await eventually { rig.phase() == nil }

        await answers([track("t1"), track("t2")])

        #expect(rig.service.state.items.map(\.trackID) == ["t2"])
        rig.service.disconnect()
    }

    @Test("a failure goes when the song was retried on another device while the stream was down")
    func retriedElsewhere() async {
        await rig.failed()
        await answers([])
        await rig.comesBack()

        await answers([track("t1")])

        #expect(rig.phase() == .finding)
        #expect(rig.row()?.reasonText == nil)
        rig.service.disconnect()
    }

    @Test("a dismissed song stays away")
    func dismissed() async {
        await rig.failed()
        await answers([])
        rig.service.dismiss("t1")
        await rig.comesBack()

        await answers([track("t1")])

        #expect(rig.phase() == nil)
        rig.service.disconnect()
    }

    @Test("a failure that comes again while the list is being read stays, with the same reason too")
    func failsMeanwhile() async {
        await rig.failed()
        await answers([])
        await rig.comesBack()
        let asked = acquisition.asked.count
        rig.push("track_acquisition_failed")
        await eventually { acquisition.asked.count > asked }

        await answers([track("t1")])

        #expect(rig.phase() == .failed)
        rig.service.disconnect()
    }

    @Test("a step of the song that comes meanwhile and changes nothing does not keep its failure")
    func droppedStep() async {
        await rig.failed()
        await answers([])
        await rig.comesBack()
        rig.push("track_acquisition_progress", "t1")
        rig.push("track_acquisition_started", "t2")
        await eventually { rig.phase("t2") == .finding }
        #expect(rig.phase() == .failed)

        await answers([track("t1", at: .downloading)])

        #expect(rig.phase() == .downloading)
        rig.service.disconnect()
    }

    @Test("a retry that is refused while the list is being read keeps its words")
    func refusedMeanwhile() async {
        await rig.failed()
        await answers([])
        await rig.comesBack()
        async let outcome = rig.service.retry("t1")
        await eventually { acquisition.retried == ["t1"] }
        acquisition.answerOldestRetry(.refused(.paused))
        _ = await outcome

        await answers([track("t1")])

        #expect(rig.phase() == .failed)
        #expect(rig.row()?.refusalText == RetryRefusal.paused.text)
        rig.service.disconnect()
    }

    @Test("only the answer to the newest question counts")
    func newestOnly() async {
        await rig.connected()
        await rig.speaks()
        await rig.comesBack()

        await answers([track("t1")])
        #expect(rig.service.state.items.isEmpty)
        await answers([track("t2")])

        #expect(rig.service.state.items.map(\.trackID) == ["t2"])
        rig.service.disconnect()
    }

    @Test("when the list cannot be read, live updates go on alone")
    func unreadable() async {
        await rig.connected()
        await rig.speaks()

        await answers(nil)
        rig.push("track_acquisition_progress")
        await eventually { rig.phase() == .downloading }

        #expect(acquisition.listsAsked == 1)
        rig.service.disconnect()
    }

    @Test("an answer that comes after sign-out shows nothing to the next account")
    func afterSignOut() async {
        await rig.connected()
        await rig.speaks()
        rig.service.disconnect()

        await answers([track("t1")])

        #expect(rig.service.state.items.isEmpty)
    }

    @Test("a status counts when the list brought nothing new for that song meanwhile")
    func statusStillCounts() async {
        await rig.started("t1")
        rig.push(text: "id: 90\nevent: resync\ndata: {}\n\n")
        await rig.asked(["t1"])
        await answers([track("t1"), track("t2")])
        #expect(rig.phase("t2") == .finding)

        acquisition.answer("t1", .missing)

        await eventually { rig.phase("t1") == nil }
        await rig.asked(["t1"])
        rig.service.disconnect()
    }

    @Test("a status that was asked before the list moved the song on is asked for again")
    func outdatedStatus() async {
        await rig.started("t1")
        rig.push(text: "id: 90\nevent: resync\ndata: {}\n\n")
        await rig.asked(["t1"])
        await answers([track("t1", at: .downloading)])
        #expect(rig.phase() == .downloading)

        acquisition.answer("t1", .pending)

        await rig.asked(["t1", "t1"])
        rig.service.disconnect()
    }
}
