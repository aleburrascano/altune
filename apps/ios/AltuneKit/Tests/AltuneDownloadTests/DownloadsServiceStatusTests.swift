import AltuneDownload
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct DownloadsServiceStatusTests {
    private let opener = FakeOpener()
    private let acquisition = FakeAcquisition()
    private let service: DownloadsService

    init() {
        service = DownloadsService(
            DownloadsService.Dependencies(
                stream: EventStream.Dependencies(
                    opener: opener, scheduler: ManualScheduler(), random: { 0 },
                    now: { Date(timeIntervalSince1970: 0) }),
                acquisition: acquisition,
                onLibraryChanged: {},
                onAudioReplaced: { _ in }
            )
        )
    }

    private var phase: Phase? { service.store.shown("t1")?.phase }

    private func started() async {
        service.connect()
        await eventually { opener.streams.count == 1 }
        opener.push(
            frameText(id: "1", event: "track_acquisition_started", json: #"{"track_id":"t1"}"#))
        await eventually { phase == .finding }
    }

    @Test("a song the server no longer knows leaves the list")
    func missing() async {
        await started()
        acquisition.reported = .missing

        await service.check(trackID: "t1")

        #expect(phase == nil)
        service.disconnect()
    }

    @Test("a status that settles a track is handed on once, and a pending one is not")
    func settled() async {
        await started()
        var handed: [EndReport] = []
        service.onSettled = { _, end in handed.append(end) }
        let ready = EndReport.ready(AcquisitionStages(searchMs: 7))

        acquisition.reported = .pending
        await service.check(trackID: "t1")
        acquisition.reported = .ended(ready)
        await service.check(trackID: "t1")

        #expect(handed == [ready])
        service.disconnect()
    }

    @Test(
        "a status check that finds the track still pending, or cannot ask, changes nothing",
        arguments: [StatusReport.pending, .unknown])
    func nothingNew(report: StatusReport) async {
        await started()
        acquisition.reported = report

        await service.check(trackID: "t1")

        #expect(phase == .finding)
        service.disconnect()
    }
}
