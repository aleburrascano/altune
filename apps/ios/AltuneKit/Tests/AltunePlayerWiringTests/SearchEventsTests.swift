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

    private func hit(_ kind: HitKind, _ id: String) -> Hit {
        Hit(kind: kind, title: id, sources: [HitSource(provider: "d", externalID: id)])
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
        let album = hit(.album, "1")
        let journey = recorder.begin { ClientEvent.beginResultTapped(env: $0, searchID: "s-9") }
        events.resultTapped(journey, hit: album, searchID: "s-9")

        #expect(types == [.resultTapped])
        #expect(sent.events[0].searchID == "s-9")

        events.detailShown(hit: album, kind: .album)
        events.detailShown(hit: album, kind: .album)

        #expect(types == [.resultTapped, .detailShown])
        #expect(sent.events[1].searchID == "s-9")
        #expect(sent.events[1].payload?["kind"] == .string("album"))
        #expect(sent.events[1].correlationID == sent.events[0].correlationID)
    }

    @Test("[track-detail.result.open] a detail opened without a tap starts its own journey")
    func detailWithoutTap() {
        events.detailShown(hit: hit(.track, "2"), kind: .track)

        #expect(types == [.detailShown])
    }

    @Test("[discover.suggestion.pick] suggestions are requested, shown, then one is picked once")
    func suggestions() {
        events.signals.suggestRequested()
        events.signals.suggestionsShown()
        events.signals.suggestionPicked(2)
        events.signals.suggestionPicked(1)

        #expect(types == [.suggestRequested, .suggestionsShown, .suggestionPicked])
        #expect(sent.events[2].payload?["picked"] == .bool(true))
        #expect(sent.events[2].payload?["picked_position"] == .int(2))
        #expect(Set(sent.events.map(\.correlationID)).count == 1)
    }

    @Test("a suggestion pick without suggestions shown sends nothing")
    func pickWithoutSuggestions() {
        events.signals.suggestionPicked(0)
        events.signals.suggestionsShown()

        #expect(types.isEmpty)
    }

    @Test("[track-detail.result.open] a picked result and a left search end the search once each")
    func searchEnds() {
        events.signals.typedSearch()
        events.signals.resultsShown("s-1", [])
        events.resultPicked(hit: hit(.track, "1"), position: 3, wasTopResult: true, searchID: "s-1")
        events.signals.searchLeft("s-1")

        #expect(types == [.searchSubmitted, .resultsShown, .resultPicked, .searchEnded])
        #expect(sent.events[2].payload?["position"] == .int(3))
        #expect(sent.events[2].payload?["was_top_result"] == .bool(true))
        #expect(sent.events[2].payload?["via"] == .string("click"))
        #expect(sent.events[3].payload?["no_pick"] == .bool(false))
    }

    @Test("[discover.result.add] an add from results sends result_picked via library_add")
    func addFromResultsIsPicked() {
        events.signals.resultsListed(
            "s-1",
            [
                ShownResult(resultSignature: "a", provider: "d", confidence: nil, externalID: "0"),
                ShownResult(
                    resultSignature: "b", provider: "d", confidence: nil, externalID: "1",
                    isTop: true),
            ])

        events.signals.resultAdded(hit(.track, "1"), "s-1")

        #expect(types == [.resultPicked])
        #expect(sent.events[0].searchID == "s-1")
        #expect(sent.events[0].payload?["via"] == .string("library_add"))
        #expect(sent.events[0].payload?["position"] == .int(1))
        #expect(sent.events[0].payload?["was_top_result"] == .bool(true))
        #expect(sent.events[0].payload?["kind"] == .string("track"))
    }

    @Test("[discover.result.add] an add of something that is not a listed result sends nothing")
    func addFromOutsideSearchSendsNothing() {
        events.signals.resultsListed(
            "s-1",
            [ShownResult(resultSignature: "a", provider: "d", confidence: nil, externalID: "0")])

        events.signals.resultAdded(hit(.track, "9"), "s-1")
        events.signals.resultAdded(hit(.track, "0"), "s-2")

        #expect(types.isEmpty)
    }

    @Test("only the newest lists are kept, so an add under a dropped search id sends nothing")
    func oldListsAreDropped() {
        let results = [
            ShownResult(resultSignature: "a", provider: "d", confidence: nil, externalID: "1")
        ]
        for id in ["s-1", "s-2", "s-3", "s-4"] { events.signals.resultsListed(id, results) }

        events.signals.resultAdded(hit(.track, "1"), "s-1")
        events.signals.resultAdded(hit(.track, "1"), "s-4")

        #expect(sent.events.map { $0.searchID } == ["s-4"])
    }

    @Test("[track-detail.result.open] a tap still sends result_picked via click")
    func tapStillSendsClick() {
        events.resultPicked(
            hit: hit(.track, "1"), position: 0, wasTopResult: false, searchID: "s-1")

        #expect(types == [.resultPicked])
        #expect(sent.events[0].payload?["via"] == .string("click"))
    }

    @Test("leaving results without a pick ends the search as no pick")
    func searchLeftWithoutPick() {
        events.signals.typedSearch()
        events.signals.resultsShown("s-1", [])
        events.signals.searchLeft("s-1")
        events.signals.searchLeft("s-1")

        #expect(types == [.searchSubmitted, .resultsShown, .searchEnded])
        #expect(sent.events[2].payload?["no_pick"] == .bool(true))
        #expect(sent.events[2].searchID == "s-1")
    }

    @Test("[discover.more.load] a next page ends when it is shown, once")
    func nextPage() {
        let finish = events.signals.pageRequested("s-4")
        finish()
        finish()

        #expect(types == [.scrolledToEndOfPage, .nextPageShown])
        #expect(sent.events[0].searchID == "s-4")
        #expect(sent.events[1].correlationID == sent.events[0].correlationID)
    }

    @Test("[discover.recent.clear] a history read after a clear says so")
    func historyRead() {
        events.signals.historyRead(4, true)

        #expect(types == [.searchHistoryRead])
        #expect(sent.events[0].payload?["reappeared"] == .int(4))
        #expect(sent.events[0].payload?["after_clear"] == .bool(true))
    }

    @Test("a failed add that was cancelled sends nothing")
    func cancelledAdd() {
        events.added(key: "k", journey: recorder.begin { ClientEvent.beginAddTapped(env: $0) })
        events.signals.addFailed("k", .cancelled)

        #expect(types == [.addTapped])
    }

    @Test("a bar named before the track is registered still ends once the save starts")
    func barNamedEarly() {
        acquisitions.barShowsName(trackID: "t9")
        events.added(key: "k", journey: recorder.begin { ClientEvent.beginAddTapped(env: $0) })
        events.signals.trackCreated("k", "t9")

        #expect(types.filter { $0 == .downloadBarShowsTrackName }.count == 1)
    }

    @Test("held journeys are bounded and cleared, and an expired one sends nothing")
    func journeysExpire() {
        for index in 0...JourneyBook<Int>.capacity {
            events.added(
                key: "k\(index)", journey: recorder.begin { ClientEvent.beginAddTapped(env: $0) })
        }
        let before = types.count
        events.signals.addFailed("k0", .network)
        #expect(types.count == before)
        events.signals.addFailed("k1", .network)
        #expect(types.count == before + 1)

        events.clear()
        events.signals.addFailed("k2", .network)
        #expect(types.count == before + 1)
    }

    @Test("a tapped result for another detail is not mixed in")
    func otherDetail() {
        let journey = recorder.begin { ClientEvent.beginResultTapped(env: $0) }
        events.resultTapped(journey, hit: hit(.album, "1"), searchID: nil)

        events.detailShown(hit: hit(.album, "2"), kind: .album)

        #expect(types == [.resultTapped, .detailShown])
        #expect(sent.events[1].correlationID != sent.events[0].correlationID)
    }
}
