import AltuneDownload
import AltunePlayerWiring
import AltuneSearch
import AltuneShared
import AltuneTelemetry
import Foundation
import Testing

private final class Collected: @unchecked Sendable {
    private let lock = NSLock()
    private var stored: [ClientEvent] = []

    var events: [ClientEvent] {
        lock.withLock { stored }
    }

    func add(_ event: ClientEvent) {
        lock.withLock { stored.append(event) }
    }
}

private final class Counter: @unchecked Sendable {
    private let lock = NSLock()
    private var count = 0

    func next() -> String {
        lock.withLock {
            count += 1
            return "j\(count)"
        }
    }
}

private struct FrozenClock: MonotonicClock {
    func nowMs() -> Int { 1_000 }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct SearchEventsTests {
    private let sent = Collected()
    private let recorder: TelemetryRecorder
    private let acquisitions: AcquisitionJourneys
    private let events: SearchEvents

    init() {
        let sent = sent
        let counter = Counter()
        recorder = TelemetryRecorder(
            journeys: JourneyEnv(clock: FrozenClock(), newCorrelationID: { counter.next() }),
            send: { sent.add($0) })
        acquisitions = AcquisitionJourneys(recorder: recorder)
        events = SearchEvents(recorder: recorder, acquisitions: acquisitions)
    }

    private var types: [EventType] {
        sent.events.map(\.type)
    }

    @Test("[discover.query.submit] a submitted search ends as results shown with the search id")
    func submitThenShown() {
        events.submitted(recorder.begin { ClientEvent.beginSearchSubmitted(env: $0) })

        events.signals.resultsShown(
            "s-1", [ShownResult(resultSignature: "sig", provider: "deezer", confidence: "high")])
        events.signals.resultsShown("s-1", [])

        #expect(types == [.searchSubmitted, .resultsShown])
        #expect(sent.events[1].searchID == "s-1")
        #expect(sent.events[1].correlationID == sent.events[0].correlationID)
    }

    @Test("[discover.query.submit] a typed search that commits starts the same journey")
    func typedThenShown() {
        events.signals.typedSearch()
        events.signals.resultsShown("s-2", [])

        #expect(types == [.searchSubmitted, .resultsShown])
        #expect(sent.events[1].searchID == "s-2")
    }

    @Test("results that nobody submitted a search for send nothing")
    func shownWithoutSubmit() {
        events.signals.resultsShown("s-1", [])

        #expect(types.isEmpty)
    }

    @Test("[discover.result.add] an add ends when the track is created and the save runs on")
    func addThenPlayable() {
        events.added(key: "k", journey: recorder.begin { ClientEvent.beginAddTapped(env: $0) })
        events.signals.trackCreated("k", "t1")

        #expect(types == [.addTapped, .trackSaveRequested, .trackCreatedResponse])
        #expect(sent.events[2].payload?["confirmed"] == .bool(true))
        #expect(sent.events[2].payload?["rollback_reason"] == .string("none"))

        events.signals.rowShowsAdded("k")
        #expect(types.suffix(2) == [.rowShowsAdded, .trackRowShown])
        #expect(sent.events[3].correlationID == sent.events[0].correlationID)
        #expect(sent.events[4].correlationID == sent.events[1].correlationID)
        events.signals.rowShowsAdded("k")
        #expect(types.count == 5)

        acquisitions.barShowsName(trackID: "t1")
        #expect(types.last == .downloadBarShowsTrackName)
        acquisitions.barShowsName(trackID: "t1")
        #expect(types.count == 6)

        acquisitions.settled(ServerStatus(trackID: "t1", status: .pending))
        #expect(types.count == 6)
        acquisitions.settled(
            ServerStatus(
                trackID: "t1", status: .ready, stages: AcquisitionStages(searchMs: 7)))

        #expect(types.suffix(2) == [.trackPlayable, .acquireFinished])
        #expect(sent.events[6].payload?["search_ms"] == .int(7))
        #expect(sent.events[7].payload?["playable"] == .bool(true))
        #expect(sent.events[6].correlationID == sent.events[1].correlationID)

        acquisitions.settled(ServerStatus(trackID: "t1", status: .ready))
        #expect(types.count == 8)
    }

    @Test("[discover.result.add] a failed add ends as not confirmed and starts no save")
    func addFails() {
        events.added(key: "k", journey: recorder.begin { ClientEvent.beginAddTapped(env: $0) })
        events.signals.addFailed("k", .network)
        events.signals.rowShowsAdded("k")

        #expect(types == [.addTapped, .trackCreatedResponse])
        #expect(sent.events[1].payload?["confirmed"] == .bool(false))
        #expect(sent.events[1].payload?["rollback_reason"] == .string("network"))
    }

    @Test("[acquisition.track.retry] a retry from a result row ends on the track's status")
    func retryFinishes() {
        events.signals.retryRequested("t2")
        acquisitions.settled(ServerStatus(trackID: "t2", status: .failed))

        #expect(types == [.retryTapped, .acquireFinished])
        #expect(sent.events[1].payload?["failed"] == .bool(true))
        #expect(sent.events[1].correlationID == sent.events[0].correlationID)
    }

    @Test("[acquisition.track.retry] a retry from the downloads list ends on the track's status")
    func listRetryFinishes() {
        let journey = recorder.begin { ClientEvent.beginRetryTapped(env: $0) }
        acquisitions.retried(trackID: "t3", journey: journey)
        acquisitions.settled(ServerStatus(trackID: "t3", status: .ready))

        #expect(types == [.retryTapped, .acquireFinished])
        #expect(sent.events[1].payload?["playable"] == .bool(true))
    }

    @Test("[track-detail.result.open] opening a result ends as the detail shown, once")
    func resultTapped() {
        let journey = recorder.begin { ClientEvent.beginResultTapped(env: $0, searchID: "s-9") }
        events.resultTapped(journey, searchID: "s-9")

        #expect(types == [.resultTapped])
        #expect(sent.events[0].searchID == "s-9")

        events.detailShown(kind: .album)
        events.detailShown(kind: .album)

        #expect(types == [.resultTapped, .detailShown])
        #expect(sent.events[1].searchID == "s-9")
        #expect(sent.events[1].payload?["kind"] == .string("album"))
        #expect(sent.events[1].correlationID == sent.events[0].correlationID)
    }

    @Test("a detail shown without a tapped result sends nothing")
    func detailWithoutTap() {
        events.detailShown(kind: .track)

        #expect(types.isEmpty)
    }
}
