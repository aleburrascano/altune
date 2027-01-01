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
struct DetailEventsTests {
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

    private func hit(_ kind: HitKind, _ id: String) -> Hit {
        Hit(kind: kind, title: id) {
            $0.sources = [HitSource(provider: "d", externalID: ExternalID(id))]
        }
    }

    @Test("[track-detail.result.open] a detail settles and is left once, on the same journey")
    func detailSettledAndLeft() {
        let album = hit(.album, "1")
        events.detailShown(hit: album, kind: .album)
        events.detailSettled(
            hit: album, DetailSettlement(kind: .albumTracks, status: .shown, count: 9))
        events.detailSettled(
            hit: album, DetailSettlement(kind: .albumTracks, status: .shown, count: 9))
        events.detailLeft(hit: album)
        events.detailLeft(hit: album)

        #expect(types == [.detailShown, .detailSettled, .detailLeft])
        #expect(sent.events[1].payload?["content_status"] == .string("ok"))
        #expect(sent.events[1].payload?["complete"] == .bool(true))
        #expect(sent.events[1].payload?["content_kind"] == .string("album_tracks"))
        #expect(sent.events[1].payload?["shown_count"] == .int(9))
        #expect(Set(sent.events.map(\.correlationID)).count == 1)
    }

    @Test("a shown list settles its detail once it has an answer, and only when it settles one")
    func listShownSettles() {
        let album = hit(.album, "1")
        events.detailShown(hit: album, kind: .album)

        events.listShown(.loading, settles: .albumTracks, on: album)
        events.listShown(.items([hit(.track, "2")]), settles: nil, on: album)
        events.listShown(.items([hit(.track, "2")]), settles: .albumTracks, on: nil)
        events.listShown(.items([hit(.track, "2")]), settles: .albumTracks, on: album)

        #expect(types == [.detailShown, .detailSettled])
        #expect(sent.events[1].payload?["shown_count"] == .int(1))
    }

    @Test("a list view settles a detail only once it has an answer")
    func settlementOfView() {
        let kind = EventDetailSettledContentKind.albumTracks

        #expect(DetailSettlement(kind: kind, list: .loading) == nil)
        #expect(DetailSettlement(kind: kind, list: .pending) == nil)
        #expect(
            DetailSettlement(kind: kind, list: .empty)
                == DetailSettlement(kind: kind, status: .empty, count: 0))
        #expect(
            DetailSettlement(kind: kind, list: .failed)
                == DetailSettlement(kind: kind, status: .failed, count: 0))
        #expect(
            DetailSettlement(kind: kind, list: .error("x"))
                == DetailSettlement(kind: kind, status: .failed, count: 0))
        #expect(
            DetailSettlement(kind: kind, list: .items([hit(.track, "1"), hit(.track, "2")]))
                == DetailSettlement(kind: kind, status: .shown, count: 2))
    }

    @Test("an unreleased detail is shown once and never opens a settled or left journey")
    func unreleasedDetail() {
        let artist = hit(.artist, "8")
        events.detailShown(hit: artist, kind: .unreleased)
        events.detailShown(hit: artist, kind: .unreleased)
        events.detailSettled(
            hit: artist, DetailSettlement(kind: .artistContent, status: .shown, count: 1))
        events.detailLeft(hit: artist)

        #expect(types == [.detailShown])
        #expect(sent.events[0].payload?["kind"] == .string("unreleased"))
    }

    @Test("a detail left before it settled sends only the left")
    func leftBeforeSettled() {
        let album = hit(.album, "5")
        events.detailShown(hit: album, kind: .album)
        events.detailLeft(hit: album)
        events.detailSettled(
            hit: album, DetailSettlement(kind: .albumTracks, status: .empty, count: 0))

        #expect(types == [.detailShown, .detailLeft])
    }

    @Test("a song page leaves no settle leg open: it never settles, and leaving it sends the left")
    func songPageNeverSettles() {
        let track = hit(.track, "5")
        events.detailShown(hit: track, kind: .track)
        events.detailSettled(
            hit: track, DetailSettlement(kind: .albumTracks, status: .shown, count: 1))
        events.detailLeft(hit: track)

        #expect(types == [.detailShown, .detailLeft])
        #expect(sent.events.first?.payload?["kind"] == .string("track"))
        #expect(Set(sent.events.map(\.correlationID)).count == 1)
    }
}
