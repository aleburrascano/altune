import AltuneDownload
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct DownloadsServiceTests {
    private let opener = FakeOpener()
    private let clock = ManualScheduler()
    private let acquisition = FakeAcquisition()
    private let libraryRefreshes = Recorder<Int>()
    private let replaced = Recorder<String>()
    private let warnings = Recorder<String>()
    private let service: DownloadsService

    init() {
        let libraryRefreshes = libraryRefreshes
        let replaced = replaced
        let warnings = warnings
        service = DownloadsService(
            DownloadsService.Dependencies(
                stream: EventStream.Dependencies(
                    opener: opener, scheduler: clock, random: { 0 },
                    now: { Date(timeIntervalSince1970: 0) }),
                acquisition: acquisition,
                onLibraryChanged: { libraryRefreshes.add(1) },
                onAudioReplaced: { replaced.add($0) },
                warn: { warnings.add($0) }
            )
        )
    }

    private func frame(_ event: String, _ json: String, id: String = "1") -> String {
        frameText(id: id, event: event, json: json)
    }

    private func connected() async {
        service.connect()
        await eventually { opener.streams.count == 1 }
    }

    private var phase: Phase? {
        service.store.state.lifecycle.entries["t1"]?.phase
    }

    @Test("a start frame shows the track on the bar and one library refresh follows")
    func startShows() async {
        await connected()
        opener.push(
            frame("track_acquisition_started", #"{"track_id":"t1","title":"First Light"}"#))
        await eventually { phase == .finding }

        #expect(service.store.state.lifecycle.entries["t1"]?.title == "First Light")
        #expect(service.store.state.stream == .live)
        #expect(libraryRefreshes.values.isEmpty)
        clock.advance(300)
        #expect(libraryRefreshes.values.count == 1)
        service.disconnect()
    }

    @Test("pausing keeps the bar, and resuming reopens from the last frame and refreshes once")
    func pauseAndResume() async {
        await connected()
        opener.push(
            frame(
                "track_acquisition_started", #"{"track_id":"t1","title":"First Light"}"#,
                id: "7"))
        await eventually { phase == .finding }
        clock.advance(300)

        service.pause()
        #expect(phase == .finding)
        service.resume()
        await eventually { opener.streams.count == 2 }

        #expect(opener.requests.map(\.lastEventID) == ["", "7"])
        #expect(phase == .finding)
        #expect(libraryRefreshes.values.count == 1)
        clock.advance(300)
        #expect(libraryRefreshes.values.count == 2)
        service.disconnect()
    }

    @Test(
        "a status check that finds the track ready finishes its bar entry and refreshes the library"
    )
    func statusFindsReady() async {
        await connected()
        opener.push(frame("track_acquisition_started", #"{"track_id":"t1","title":"First Light"}"#))
        await eventually { phase == .finding }
        acquisition.reported = .reported(ServerStatus(trackID: "t1", status: .ready))

        let outcome = await service.check(trackID: "t1")

        #expect(acquisition.statusCalls == ["t1"])
        #expect(outcome == .reported(ServerStatus(trackID: "t1", status: .ready)))
        #expect(phase == .finishing)
        service.disconnect()
    }

    @Test("a status that settles a track is handed on once, and a pending one is not")
    func statusSettledIsHandedOn() async {
        await connected()
        var handed: [ServerStatus] = []
        service.onSettled = { handed.append($0) }
        let ready = ServerStatus(
            trackID: "t1", status: .ready, stages: AcquisitionStages(searchMs: 7))

        acquisition.reported = .reported(ServerStatus(trackID: "t1", status: .pending))
        _ = await service.check(trackID: "t1")
        acquisition.reported = .reported(ready)
        _ = await service.check(trackID: "t1")

        #expect(handed == [ready])
        service.disconnect()
    }

    @Test("a status check that finds the track still pending, or cannot ask, changes nothing")
    func statusChangesNothing() async {
        await connected()
        opener.push(frame("track_acquisition_started", #"{"track_id":"t1","title":"First Light"}"#))
        await eventually { phase == .finding }

        acquisition.reported = .reported(ServerStatus(trackID: "t1", status: .pending))
        _ = await service.check(trackID: "t1")
        #expect(phase == .finding)

        acquisition.reported = .unavailable(.offline)
        #expect(await service.check(trackID: "t1") == .unavailable(.offline))
        #expect(phase == .finding)
        service.disconnect()
    }

    @Test("resuming asks the server about every track still running on the bar")
    func resumeChecksRunning() async {
        await connected()
        opener.push(frame("track_acquisition_started", #"{"track_id":"t1","title":"First Light"}"#))
        await eventually { phase == .finding }
        service.pause()

        service.resume()
        await eventually { acquisition.statusCalls == ["t1"] }
        service.disconnect()
    }

    @Test("resuming with no stream yet connects fresh")
    func resumeWithoutConnect() async {
        service.resume()
        await eventually { opener.streams.count == 1 }
        #expect(opener.requests.map(\.lastEventID) == [""])
        service.disconnect()
    }

    @Test("resuming a stream that was never paused changes nothing")
    func resumeWithoutPause() async {
        await connected()
        service.resume()
        clock.advance(300)
        #expect(opener.requests.count == 1)
        #expect(libraryRefreshes.values.isEmpty)
        service.disconnect()
    }

    @Test("a burst of frames shares one library refresh")
    func refreshIsShared() async {
        await connected()
        opener.push(frame("resync", "{}", id: "1") + frame("playlist_created", "{}", id: "2"))
        await eventually { clock.pending == 2 }
        clock.advance(300)

        #expect(libraryRefreshes.values.count == 1)
        service.disconnect()
    }

    @Test("a finished track tells the app its audio was replaced, lingers as done, then leaves")
    func lingers() async {
        await connected()
        opener.push(frame("track_acquisition_started", #"{"track_id":"t1"}"#))
        await eventually { phase == .finding }
        opener.push(frame("track_acquisition_completed", #"{"track_id":"t1"}"#, id: "2"))
        await eventually { phase == .finishing }
        #expect(replaced.values == ["t1"])

        clock.advance(500)
        #expect(phase == .done)
        clock.advance(1_200)
        #expect(phase == nil)
        #expect(service.store.state.lifecycle.statuses["t1"] == .ready)
        service.disconnect()
    }

    @Test("a failed track stays until it is dismissed, and its old failure does not bring it back")
    func failureLingers() async {
        await connected()
        opener.push(frame("track_acquisition_failed", #"{"track_id":"t1"}"#))
        await eventually { phase == .failed }

        clock.advance(50_000)
        #expect(phase == .failed)
        service.dismiss(trackID: "t1")
        #expect(phase == nil)
        #expect(service.store.state.lifecycle.statuses["t1"] == .failed)
        opener.push(frame("track_acquisition_failed", #"{"track_id":"t1"}"#, id: "2"))
        opener.push(frame("track_acquisition_failed", #"{"track_id":"t2"}"#, id: "3"))
        await eventually { service.store.state.lifecycle.entries["t2"]?.phase == .failed }
        #expect(phase == nil)
        service.disconnect()
    }

    @Test("a frame it does not know changes nothing and is logged")
    func unknownFrame() async {
        await connected()
        opener.push(frame("track_teleported", #"{"track_id":"t1"}"#))
        opener.push(frame("track_acquisition_started", #"{"track_id":"t2"}"#, id: "2"))
        await eventually { service.store.state.lifecycle.entries["t2"] != nil }

        #expect(phase == nil)
        #expect(warnings.values.contains { $0.contains("track_teleported") })
        service.disconnect()
    }

    @Test("a retry the server accepts restarts the entry and refreshes the library")
    func retryStarted() async {
        await connected()
        opener.push(frame("track_acquisition_failed", #"{"track_id":"t1"}"#))
        await eventually { phase == .failed }

        let outcome = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }
        acquisition.answer(.started)

        #expect(await outcome.value == .started)
        #expect(phase == .finding)
        #expect(service.store.state.lifecycle.statuses["t1"] == .pending)
        clock.advance(300)
        #expect(libraryRefreshes.values.count == 1)
        service.disconnect()
    }

    @Test("a retry the server refuses keeps the failed entry, a minute later too")
    func retryRefused() async {
        await connected()
        opener.push(frame("track_acquisition_failed", #"{"track_id":"t1"}"#))
        await eventually { phase == .failed }

        let outcome = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }
        acquisition.answer(.refused(.coolingDown))

        #expect(await outcome.value == .refused(.coolingDown))
        clock.advance(60_000)
        #expect(phase == .failed)
        #expect(libraryRefreshes.values.count == 1)
        service.disconnect()
    }

    @Test("two retries of one track in a row send one request and share its answer")
    func retryOnce() async {
        await connected()
        let first = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }
        let second = Task { await service.retry(trackID: "t1") }
        for _ in 0..<20 { await Task.yield() }
        acquisition.answer(.started)

        #expect(await first.value == .started)
        #expect(await second.value == .started)
        #expect(acquisition.calls == ["t1"])
        service.disconnect()
    }

    @Test("disconnecting clears the bar, every timer and the stream")
    func disconnect() async {
        await connected()
        opener.push(frame("track_acquisition_failed", #"{"track_id":"t1"}"#))
        await eventually { phase == .failed }

        service.disconnect()

        #expect(service.store.state == DownloadsStore(scheduler: clock).state)
        #expect(clock.pending == 0)
        opener.push(frame("track_acquisition_started", #"{"track_id":"t1"}"#, id: "2"))
        for _ in 0..<50 { await Task.yield() }
        #expect(phase == nil)
    }

    @Test("an answer that arrives after disconnecting changes nothing")
    func lateRetryAnswer() async {
        await connected()
        let outcome = Task { await service.retry(trackID: "t1") }
        await eventually { acquisition.isWaiting }

        service.disconnect()
        acquisition.answer(.started)

        #expect(await outcome.value == .started)
        #expect(phase == nil)
        #expect(clock.pending == 0)
    }
}
