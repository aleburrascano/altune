import AltuneDownload
import Foundation
import Testing

@MainActor
private final class GatedAcquisition: AcquisitionPort {
    private(set) var statusCalls: [String] = []
    private var waiting: [CheckedContinuation<StatusOutcome, Never>] = []

    func retry(trackID: String) async -> RetryOutcome {
        .started
    }

    func status(trackID: String) async -> StatusOutcome {
        statusCalls.append(trackID)
        return await withCheckedContinuation { waiting.append($0) }
    }

    func answer(_ outcome: StatusOutcome) {
        waiting.removeFirst().resume(returning: outcome)
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct DownloadsServiceSettledTests {
    private let opener = FakeOpener()
    private let acquisition = GatedAcquisition()
    private let settled = Recorder<ServerStatus>()
    private let service: DownloadsService

    init() {
        let settled = settled
        service = DownloadsService(
            DownloadsService.Dependencies(
                stream: EventStream.Dependencies(
                    opener: opener, scheduler: ManualScheduler(), random: { 0 },
                    now: { Date(timeIntervalSince1970: 0) }),
                acquisition: acquisition,
                onLibraryChanged: {},
                onAudioReplaced: { _ in },
                warn: { _ in }
            )
        )
        service.onSettled = { settled.add($0) }
    }

    private func connected() async {
        service.connect()
        await eventually { opener.streams.count == 1 }
    }

    private func frame(_ event: String) -> String {
        frameText(id: "1", event: event, json: #"{"track_id":"t1"}"#)
    }

    @Test("a completed frame reads the status once and hands the settled status over once")
    func completedFrame() async {
        await connected()

        opener.push(frame("track_acquisition_completed"))
        await eventually { acquisition.statusCalls == ["t1"] }
        acquisition.answer(.reported(ServerStatus(trackID: "t1", status: .ready)))
        await eventually { settled.values.count == 1 }

        #expect(settled.values == [ServerStatus(trackID: "t1", status: .ready)])
        service.disconnect()
    }

    @Test("a failed frame hands the failed status over with its reason")
    func failedFrame() async {
        await connected()

        opener.push(frame("track_acquisition_failed"))
        await eventually { acquisition.statusCalls == ["t1"] }
        let failed = ServerStatus(trackID: "t1", status: .failed, failureReason: "no match")
        acquisition.answer(.reported(failed))
        await eventually { settled.values.count == 1 }

        #expect(settled.values == [failed])
        service.disconnect()
    }

    @Test("a pending reply hands nothing over")
    func pendingReply() async {
        await connected()

        opener.push(frame("track_acquisition_completed"))
        await eventually { acquisition.statusCalls == ["t1"] }
        acquisition.answer(.reported(ServerStatus(trackID: "t1", status: .pending)))
        await Task.yield()
        await Task.yield()

        #expect(settled.values.isEmpty)
        service.disconnect()
    }

    @Test("an unavailable reply hands nothing over")
    func unavailableReply() async {
        await connected()

        opener.push(frame("track_acquisition_completed"))
        await eventually { acquisition.statusCalls == ["t1"] }
        acquisition.answer(.unavailable(.offline))
        await Task.yield()
        await Task.yield()

        #expect(settled.values.isEmpty)
        service.disconnect()
    }

    @Test("a reply that arrives after disconnect hands nothing over")
    func replyAfterDisconnect() async {
        await connected()

        opener.push(frame("track_acquisition_completed"))
        await eventually { acquisition.statusCalls == ["t1"] }
        service.disconnect()
        acquisition.answer(.reported(ServerStatus(trackID: "t1", status: .ready)))
        await Task.yield()
        await Task.yield()

        #expect(settled.values.isEmpty)
    }
}
