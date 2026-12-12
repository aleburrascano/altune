import AltuneLibrary
import AltunePlayerWiring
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

private struct FrozenClock: MonotonicClock {
    func nowMs() -> Int { 1_000 }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct LibraryEventsTests {
    private let sent = Collected()
    private let events: LibraryEvents

    init() {
        let sent = sent
        let recorder = TelemetryRecorder(
            journeys: JourneyEnv(clock: FrozenClock(), newCorrelationID: { "j1" }),
            send: { sent.add($0) })
        events = LibraryEvents(recorder: recorder)
    }

    @Test("[playlists.create] a playlist change sends its kind, then whether it worked")
    func playlistChange() {
        let finish = events.signals.playlistChange(.create)
        finish(true)
        finish(false)

        #expect(sent.events.map(\.type) == [.playlistChangeRequested, .playlistChangeFinished])
        #expect(sent.events[0].payload?["kind"] == .string("create"))
        #expect(sent.events[1].payload?["succeeded"] == .bool(true))
    }

    @Test("[library-browse.tracks.scroll] a list end near ends as the next page shown, once")
    func listEndNear() {
        let finish = events.signals.listEndNear()
        finish()
        finish()

        #expect(sent.events.map(\.type) == [.listEndNear, .nextPageShown])
        #expect(sent.events[1].correlationID == sent.events[0].correlationID)
    }

    @Test("[library-selection.delete.confirm] a bulk delete sends its item count, then the result")
    func selectionDelete() {
        let finish = events.signals.selectionDelete(3)
        finish(2, 1)

        #expect(sent.events.map(\.type) == [.selectionActionConfirmed, .selectionActionFinished])
        #expect(sent.events[0].payload?["kind"] == .string("delete"))
        #expect(sent.events[0].payload?["items"] == .int(3))
        #expect(sent.events[1].payload?["all_items_done"] == .bool(false))
        #expect(sent.events[1].payload?["items_done"] == .int(2))
        #expect(sent.events[1].payload?["items_failed"] == .int(1))
    }
}
