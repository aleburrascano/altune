import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Foundation
import Testing

private final class Sink: @unchecked Sendable {
    var events: [ClientEvent] = []
}

private final class SteppedClock: MonotonicClock, @unchecked Sendable {
    var now = 1_000

    func nowMs() -> Int { now }
}

private struct Rig {
    let sink = Sink()
    let clock = SteppedClock()
    let recorder: TelemetryRecorder
    let taps: NavTaps

    init() {
        let sink = sink
        let env = JourneyEnv(clock: clock, newCorrelationID: { "nav-1" })
        recorder = TelemetryRecorder(journeys: env) { sink.events.append($0) }
        taps = NavTaps(recorder: recorder)
    }

    func tap(_ route: String) {
        let revisit = taps.revisit(route)
        let journey = recorder.begin { ClientEvent.beginNavTapped(env: $0, revisit: revisit) }
        taps.started(journey, route: route)
    }
}

@Suite(.timeLimit(.minutes(1)))
struct NavTapsTests {
    @Test(
        "[app-shell.tab.select] a tap sends nav_tapped, and the screen showing its content ends it")
    func tapThenVisible() {
        let rig = Rig()
        rig.tap("/library")
        rig.clock.now += 80
        rig.taps.visible("/library")
        #expect(rig.sink.events.map(\.type) == [.navTapped, .screenContentVisible])
        #expect(rig.sink.events[0].payload?["revisit"] == .bool(false))
        #expect(rig.sink.events[1].correlationID == "nav-1")
        #expect(rig.sink.events[1].payload?["elapsed_ms"] == .int(80))
        #expect(rig.taps.current == "/library")
    }

    @Test("a screen that was shown and then left is a revisit")
    func revisit() {
        let rig = Rig()
        rig.taps.visible("/library")
        rig.taps.visible("/settings")
        rig.tap("/library")
        #expect(rig.sink.events[0].payload?["revisit"] == .bool(true))
    }

    @Test(
        "a screen shown for the first time is not a revisit, whichever of tap and appear is first")
    func firstVisitEitherOrder() {
        let rig = Rig()
        rig.taps.visible("/discover")
        rig.tap("/library")
        rig.taps.visible("/library")
        rig.taps.visible("/settings")
        rig.taps.visible("/library")
        rig.tap("/settings")
        #expect(rig.sink.events[0].payload?["revisit"] == .bool(false))
        #expect(rig.sink.events[2].payload?["revisit"] == .bool(true))
    }

    @Test("[app-shell.tab.select] a screen that appears before the tap is recorded still ends it")
    func appearBeforeTap() {
        let rig = Rig()
        rig.taps.visible("/discover")
        rig.taps.visible("/library")
        rig.clock.now += 40
        rig.tap("/library")
        #expect(rig.sink.events.map(\.type) == [.navTapped, .screenContentVisible])
        #expect(rig.sink.events[0].payload?["revisit"] == .bool(false))
        #expect(rig.sink.events[1].correlationID == "nav-1")
        #expect(rig.taps.current == "/library")
    }

    @Test(
        "another screen appearing does not end the tap, and a screen shown with no tap sends nothing"
    )
    func otherScreen() {
        let rig = Rig()
        rig.taps.visible("/settings")
        rig.tap("/library")
        rig.taps.visible("/settings")
        #expect(rig.sink.events.map(\.type) == [.navTapped])
    }
}
