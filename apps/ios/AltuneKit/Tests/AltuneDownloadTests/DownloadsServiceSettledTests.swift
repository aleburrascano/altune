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

    private func push(_ id: String, _ event: String, track: String) {
        opener.push(frameText(id: id, event: event, json: #"{"track_id":"\#(track)"}"#))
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

    @Test("a shown phase confirms an expected one by rank, and a failure only confirms a failure")
    func confirms() {
        #expect(Phase.finishing.confirms(.finishing))
        #expect(Phase.done.confirms(.finishing))
        #expect(!Phase.downloading.confirms(.finishing))
        #expect(!Phase.failed.confirms(.finishing))
        #expect(Phase.failed.confirms(.failed))
        #expect(!Phase.done.confirms(.failed))
        #expect(Phase.downloading.confirms(.finding))
    }

    @Test("a lifecycle frame tells the state hook its source and whether the store matches")
    func stateChanged() async {
        let sources = Recorder<DownloadsService.StateSource>()
        let shown = Recorder<Bool>()
        service.onStateChanged = { source in
            sources.add(source)
            return { shown.add($0) }
        }
        await connected()

        push("1", "track_acquisition_started", track: "t1")
        await eventually { shown.values.count == 1 }
        push("2", "track_acquisition_completed", track: "t1")
        await eventually { shown.values.count == 2 }
        push("3", "track_acquisition_failed", track: "t2")
        await eventually { shown.values.count == 3 }

        #expect(sources.values == [.sse, .sse, .sse])
        #expect(shown.values == [true, true, true])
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
