import AltuneShared
import AltuneTelemetry
import Foundation
import Testing

private final class SteppedClock: MonotonicClock, @unchecked Sendable {
    var now = 1_000

    func nowMs() -> Int { now }
}

private final class MemoryStore: LifecycleStore, @unchecked Sendable {
    var text: String?

    func read() -> String? { text }

    func write(_ text: String) { self.text = text }
}

private final class Counter: @unchecked Sendable {
    private var count = 0

    func next() -> String {
        count += 1
        return "journey-\(count)"
    }
}

@MainActor
private final class Rig {
    let clock = SteppedClock()
    let store = MemoryStore()
    var events: [ClientEvent] = []
    var day = "2026-12-10"
    var route = "/library"
    var online = true
    private let counter = Counter()

    var types: [EventType] { events.map(\.type) }

    func make() -> AppLifecycle {
        let counter = counter
        return AppLifecycle(
            LifecycleDeps(
                journeys: JourneyEnv(clock: clock, newCorrelationID: { counter.next() }),
                record: { [self] event in events.append(event) },
                store: store,
                clock: clock,
                isOnline: { [self] in online },
                today: { [self] in day },
                route: { [self] in route }))
    }
}

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct AppLifecycleTests {
    @Test("a launch sends process_started with whether the device is offline")
    func processStarted() {
        let rig = Rig()
        rig.online = false
        _ = rig.make()
        #expect(rig.types == [.processStarted])
        #expect(rig.events[0].payload?["offline"] == .bool(true))
    }

    @Test("first_frame and app_usable both end the launch journey, each once")
    func launchEnds() {
        let rig = Rig()
        let lifecycle = rig.make()
        rig.clock.now += 120
        lifecycle.firstFrame()
        rig.clock.now += 380
        lifecycle.usable()
        lifecycle.firstFrame()
        lifecycle.usable()
        #expect(rig.types == [.processStarted, .firstFrame, .appUsable])
        #expect(rig.events[1].correlationID == "journey-1")
        #expect(rig.events[1].payload?["elapsed_ms"] == .int(120))
        #expect(rig.events[2].correlationID == "journey-1")
        #expect(rig.events[2].payload?["elapsed_ms"] == .int(500))
    }

    @Test("signing in starts a session, and leaving the app ends it and sends the resume events")
    func sessionAndResume() {
        let rig = Rig()
        let lifecycle = rig.make()
        lifecycle.signedIn(true)
        lifecycle.sceneBackgrounded()
        lifecycle.sceneForegrounded()
        #expect(
            rig.types == [
                .processStarted, .sessionStarted, .appBackgrounded, .sessionEnded,
                .appForegrounded, .sessionStarted, .appUsable, .appUsable,
            ])
        let ended = rig.events[3]
        #expect(ended.correlationID == "journey-2")
        #expect(ended.payload?["crashed"] == .bool(false))
        #expect(rig.events[7].payload?["same_screen"] == .bool(true))
    }

    @Test("coming back on another screen says it is not the same screen")
    func otherScreen() {
        let rig = Rig()
        let lifecycle = rig.make()
        lifecycle.signedIn(true)
        lifecycle.sceneBackgrounded()
        rig.route = "/search"
        lifecycle.sceneForegrounded()
        #expect(rig.events.last?.payload?["same_screen"] == .bool(false))
    }

    @Test("nothing but the launch is sent while nobody is signed in")
    func signedOutSendsNoSession() {
        let rig = Rig()
        let lifecycle = rig.make()
        lifecycle.sceneBackgrounded()
        lifecycle.sceneForegrounded()
        #expect(rig.types == [.processStarted])
    }

    @Test("a crash is named in session_ended and kept for the day")
    func crash() {
        let rig = Rig()
        let lifecycle = rig.make()
        lifecycle.signedIn(true)
        lifecycle.crashed(.native)
        lifecycle.sceneBackgrounded()
        let ended = rig.events.last { $0.type == .sessionEnded }
        #expect(ended?.payload?["crashed"] == .bool(true))
        #expect(ended?.payload?["crash_kind"] == .string("native"))
        #expect(rig.store.text?.contains("native") == true)
    }

    @Test("the first sign-in of a new day sends user_day_ended for the day before, with its crash")
    func dayEnded() {
        let rig = Rig()
        rig.store.text = "{\"day\":\"2026-12-09\",\"crash\":\"oom\"}"
        let lifecycle = rig.make()
        lifecycle.signedIn(true)
        let ended = rig.events.first { $0.type == .userDayEnded }
        #expect(ended?.payload?["crashed"] == .bool(true))
        #expect(ended?.payload?["crash_kind"] == .string("oom"))
    }

    @Test("the same day sends no user_day_ended, and an unreadable record is replaced")
    func sameDay() {
        let rig = Rig()
        rig.store.text = "not json"
        let lifecycle = rig.make()
        lifecycle.signedIn(true)
        #expect(!rig.types.contains(.userDayEnded))
        #expect(rig.store.text?.contains("2026-12-10") == true)
    }

    @Test("an hour in the foreground sends foreground_hour_counted with the worst hang")
    func foregroundHour() {
        let rig = Rig()
        let lifecycle = rig.make()
        lifecycle.signedIn(true)
        lifecycle.hung(forMs: 250)
        lifecycle.hung(forMs: 90)
        rig.clock.now += AppLifecycle.foregroundHourMs - 1
        lifecycle.tick()
        #expect(!rig.types.contains(.foregroundHourCounted))
        rig.clock.now += 1
        lifecycle.tick()
        let counted = rig.events.last { $0.type == .foregroundHourCounted }
        #expect(counted?.payload?["max_hang_ms"] == .int(250))
    }

    @Test("frames over their budget become hitch time per second on the route")
    func animation() {
        let rig = Rig()
        let lifecycle = rig.make()
        lifecycle.signedIn(true)
        lifecycle.frame(durationMs: 16, expectedMs: 16)
        lifecycle.frame(durationMs: 50, expectedMs: 16)
        lifecycle.frame(durationMs: 34, expectedMs: 16)
        lifecycle.sampleAnimation()
        let sampled = rig.events.last { $0.type == .animationSampled }
        #expect(sampled?.payload?["route"] == .string("/library"))
        #expect(sampled?.payload?["hitch_ms_per_second"] == .number(52.0 / 0.1))
        lifecycle.sampleAnimation()
        #expect(rig.types.filter { $0 == .animationSampled }.count == 1)
    }
}
