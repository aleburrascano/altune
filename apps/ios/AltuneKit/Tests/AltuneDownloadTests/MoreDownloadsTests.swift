import AltuneDownload
import Testing

@MainActor
@Suite("When the server runs more songs than it lists", .timeLimit(.minutes(1)))
struct MoreDownloadsTests {
    private let rig = ServiceRig()
    private var state: DownloadsState { rig.service.state }
    private var listsAsked: Int { rig.acquisition.listsAsked }

    private func tracks(_ ids: TrackID...) -> [ListedTrack] {
        ids.map {
            ListedTrack(
                id: $0, phase: .finding, names: TrackNames(title: "Song", artist: "Ada Artist"))
        }
    }

    private func listedInPart() async {
        await rig.connected()
        await rig.speaks()
        await rig.listed(tracks("t1", "t2"), partOf: 3)
        #expect(state.moreText == "Showing 2 downloads. The rest appear as these finish.")
    }

    private func asked(
        _ count: Int, sourceLocation: SourceLocation = #_sourceLocation
    ) async {
        await eventually("the list was not read again", sourceLocation: sourceLocation) {
            listsAsked >= count
        }
        await rig.tasksRan()
        #expect(listsAsked == count, sourceLocation: sourceLocation)
    }

    @Test(
        "the next songs are read when one ends, until the list shows them all",
        arguments: [
            "track_acquisition_completed", "track_acquisition_failed", "track_replace_failed",
            "track_deleted",
        ])
    func readsNext(end: String) async {
        await listedInPart()

        rig.push(end, "t1")
        await asked(2)
        await rig.listed(tracks("t2", "t3"))

        #expect(rig.phase("t2") == .finding)
        #expect(rig.phase("t3") == .finding)
        #expect(state.moreText == nil)
        rig.push("track_acquisition_failed", "t2")
        await eventually { rig.phase("t2") == .failed }
        await asked(2)
        rig.service.disconnect()
    }

    @Test("many songs that end during a read cost one more read, not one for each")
    func oneReadAtATime() async {
        await listedInPart()
        rig.push("track_acquisition_failed", "t1")
        await asked(2)
        for id in ["t2", "t8", "t9"] { rig.push("track_acquisition_failed", TrackID(id)) }
        await eventually { rig.phase("t9") == .failed }
        #expect(listsAsked == 2)

        await rig.listed(tracks("t3"), partOf: 5)
        await asked(3)
        await rig.listed(tracks("t3", "t4"), partOf: 3)

        #expect(rig.phase("t4") == .finding)
        #expect(state.moreText != nil)
        rig.service.disconnect()
    }

    @Test("a read that fails changes nothing, and the next end reads again")
    func readFails() async {
        await listedInPart()
        rig.push("track_acquisition_failed", "t1")
        await rig.listed(nil)
        #expect(state.moreText != nil)

        rig.push("track_acquisition_failed", "t9")
        await asked(3)
        await rig.listed(tracks("t2"))

        #expect(state.moreText == nil)
        rig.service.disconnect()
    }

    @Test("nothing is said of more once no song on the screen runs")
    func noneRuns() async {
        await listedInPart()

        rig.push("track_acquisition_failed", "t1")
        rig.push("track_acquisition_failed", "t2")
        await eventually { rig.phase("t2") == .failed }

        #expect(state.moreText == nil)
        #expect(state.bar?.heading == "2 failed")
        rig.service.disconnect()
    }

    @Test(
        "the total is compared with the songs that run on the screen, not with the list",
        arguments: [(3, false), (4, true)])
    func comparesRows(total: Int, isMissingSome: Bool) async {
        await listedInPart()
        rig.push("track_acquisition_failed", "t2")

        await rig.listed(tracks("t3", "t4"), partOf: total)

        #expect(rig.phase("t1") == .finding)
        #expect((state.moreText != nil) == isMissingSome)
        rig.service.disconnect()
    }

    @Test("a finished song that keeps its row for a moment does not count as one that runs")
    func finishedKeepsRow() async {
        await listedInPart()
        rig.push("track_acquisition_completed", "t1")

        await rig.listed(tracks("t2", "t3"), partOf: 3)

        #expect(rig.phase("t1") == .finishing)
        #expect(state.moreText != nil)
        rig.service.disconnect()
    }

    @Test("a song without a row that is deleted brings a read too")
    func deletedUnseen() async {
        await listedInPart()

        rig.push("track_deleted", "t3")
        await asked(2)
        await rig.listed(tracks("t1", "t2"))

        #expect(state.moreText == nil)
        rig.service.disconnect()
    }

    @Test("a read that an end started never clears the failure that came with that end")
    func keepsItsFailure() async {
        await listedInPart()

        rig.push("track_replace_failed", "t1")
        await rig.listed(tracks("t1", "t2"), partOf: 3)

        #expect(rig.phase("t1") == .failed)
        rig.service.disconnect()
    }

    @Test("a failure that comes during a read stays when the next read lists the song")
    func keepsFailureOfARead() async {
        await listedInPart()
        rig.push("track_acquisition_failed", "t2")
        await asked(2)
        rig.push("track_replace_failed", "t1")
        await eventually { rig.phase("t1") == .failed }

        await rig.listed(tracks("t1", "t3"), partOf: 3)
        await asked(3)
        await rig.listed(tracks("t1", "t3"), partOf: 3)

        #expect(rig.phase("t1") == .failed)
        #expect(rig.phase("t3") == .finding)
        rig.service.disconnect()
    }

    @Test("a whole list costs no further read when a song ends")
    func whole() async {
        await rig.connected()
        await rig.speaks()
        await rig.listed(tracks("t1", "t2"))
        #expect(state.moreText == nil)

        rig.push("track_acquisition_completed", "t1")
        await eventually { rig.phase("t1") == .finishing }

        await asked(1)
        rig.service.disconnect()
    }

    @Test("a song that starts or moves on brings no read, only one that ends does")
    func onlyEndsRead() async {
        await listedInPart()

        rig.push("track_acquisition_progress", "t1")
        rig.push("track_acquisition_started", "t9")
        await eventually { rig.phase("t9") == .finding }

        await asked(1)
        rig.service.disconnect()
    }

    @Test("sign-out forgets it, so the next account reads nothing of it")
    func signOut() async {
        await listedInPart()
        rig.service.disconnect()
        rig.service.connect()
        await eventually { rig.opener.streams.count == 2 }
        await rig.speaks()

        for id in ["t5", "t6"] { rig.push("track_acquisition_started", TrackID(id)) }
        await eventually { rig.phase("t6") == .finding }

        #expect(state.moreText == nil)
        #expect(state.bar?.heading == "Downloading 2 songs")
        rig.service.disconnect()
    }
}
