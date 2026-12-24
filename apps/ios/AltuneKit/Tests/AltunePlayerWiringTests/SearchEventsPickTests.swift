import AltuneDownload
import AltunePlayerWiring
import AltuneSearch
import AltuneSearchTesting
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
struct SearchEventsPickTests {
    private let sent = Collected()
    private let events: SearchEvents

    init() {
        let sent = sent
        let counter = Counter()
        let recorder = TelemetryRecorder(
            journeys: JourneyEnv(clock: FrozenClock(), newCorrelationID: { counter.next() }),
            send: { sent.add($0) })
        events = SearchEvents(
            recorder: recorder, acquisitions: AcquisitionJourneys(recorder: recorder))
    }

    private var types: [EventType] {
        sent.events.map(\.type)
    }

    private var searchIDs: [String?] {
        sent.events.map(\.searchID)
    }

    private func hit(_ kind: HitKind, _ id: String) -> Hit {
        Hit(kind: kind, title: id) {
            $0.sources = [HitSource(provider: "d", externalID: ExternalID(id))]
        }
    }

    private func listed(_ externalID: String, isTop: Bool = false) -> ShownResult {
        ShownResult {
            $0.provider = "d"
            $0.externalID = ExternalID(externalID)
            $0.isTop = isTop
        }
    }

    @Test("[discover.result.add] an add from results sends result_picked via library_add")
    func addFromResultsIsPicked() {
        events.signals.resultsListed("s-1", [listed("0"), listed("1", isTop: true)])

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
        events.signals.resultsListed("s-1", [listed("0")])

        events.signals.resultAdded(hit(.track, "9"), "s-1")
        events.signals.resultAdded(hit(.track, "0"), "s-2")

        #expect(types.isEmpty)
    }

    @Test("only the newest lists are kept, so an add under a dropped search id sends nothing")
    func oldListsAreDropped() {
        for number in 1...17 { events.signals.resultsListed("s-\(number)", [listed("1")]) }

        events.signals.resultAdded(hit(.track, "1"), "s-1")
        events.signals.resultAdded(hit(.track, "1"), "s-17")

        #expect(searchIDs == ["s-17"])
    }

    @Test("a detail opened, left, then returned to after three adds still sends its add")
    func detailSurvivesThreeAdds() {
        for id in ["opened", "add-1", "add-2", "add-3"] {
            events.signals.resultsListed(SearchID(id), [listed("1")])
        }

        events.signals.resultAdded(hit(.track, "1"), "opened")

        #expect(searchIDs == ["opened"])
    }

    @Test("[track-detail.result.open] a tap still sends result_picked via click")
    func tapStillSendsClick() {
        events.resultPicked(
            hit: hit(.track, "1"), position: 0, wasTopResult: false, searchID: "s-1")

        #expect(types == [.resultPicked])
        #expect(sent.events[0].payload?["via"] == .string("click"))
    }

    private func signed(_ id: String, _ signature: String) -> Hit {
        Hit(kind: .track, title: id) {
            $0.sources = [HitSource(provider: "d", externalID: ExternalID(id))]
            $0.resultSignature = ResultSignature(signature)
        }
    }

    @Test("a click names the picked result by its signature, whatever position it sends")
    func clickCarriesSignature() {
        events.resultPicked(
            hit: signed("1", "track|a|b"), position: 0, wasTopResult: false, searchID: "s-1")

        #expect(sent.events[0].payload?["result_signature"] == .string("track|a|b"))
    }

    @Test("an add from results names the picked result by its signature")
    func addCarriesSignature() {
        events.signals.resultsListed("s-1", [listed("0"), listed("1")])

        events.signals.resultAdded(signed("1", "track|a|b"), "s-1")

        #expect(sent.events[0].payload?["via"] == .string("library_add"))
        #expect(sent.events[0].payload?["result_signature"] == .string("track|a|b"))
    }
}
