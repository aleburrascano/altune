import AltuneShared
import Foundation

public protocol LifecycleStore: Sendable {
    func read() -> String?
    func write(_ text: String)
}

public struct LifecycleDeps {
    let journeys: JourneyEnv
    let record: (ClientEvent) -> Void
    let store: any LifecycleStore
    let clock: any MonotonicClock
    let isOnline: () -> Bool
    let today: () -> String
    let route: () -> String

    public init(
        journeys: JourneyEnv,
        record: @escaping (ClientEvent) -> Void,
        store: any LifecycleStore,
        clock: any MonotonicClock,
        isOnline: @escaping () -> Bool,
        today: @escaping () -> String,
        route: @escaping () -> String
    ) {
        self.journeys = journeys
        self.record = record
        self.store = store
        self.clock = clock
        self.isOnline = isOnline
        self.today = today
        self.route = route
    }
}

private struct DayRecord: Codable, Equatable {
    var day: String
    var crash: String?
}

@MainActor
public final class AppLifecycle {
    public static let foregroundHourMs = 3_600_000

    private let deps: LifecycleDeps
    private let launch: StartedJourney<ProcessStartedStart>
    private let launchUsable: Journey<ProcessStartedStart>
    private var signedIn = false
    private var session: Journey<SessionStartedStart>?
    private var sessionCrash: EventSessionEndedCrashKind?
    private var away: (journey: Journey<AppBackgroundedStart>, route: String)?
    private var day: DayRecord?
    private var foregroundSinceMs: Int?
    private var foregroundCountedMs = 0
    private var worstHangMs = 0
    private var sampler = HitchSampler()

    public init(_ deps: LifecycleDeps) {
        self.deps = deps
        launch = ClientEvent.beginProcessStarted(env: deps.journeys, offline: !deps.isOnline())
        launchUsable = launch.journey.fork()
        deps.record(launch.event)
        foregroundSinceMs = deps.clock.nowMs()
    }

    public func firstFrame() {
        send(ClientEvent.endFirstFrame(journey: launch.journey))
    }

    public func usable() {
        send(ClientEvent.endAppUsable(journey: launchUsable, usable: true))
    }

    public func crashed(_ kind: EventSessionEndedCrashKind) {
        sessionCrash = kind
        guard var current = day else { return }
        current.crash = kind.rawValue
        day = current
        save(current)
    }

    public func signedIn(_ isSignedIn: Bool) {
        if isSignedIn {
            guard !signedIn else { return }
            signedIn = true
            checkDay()
            startSession()
        } else {
            signedIn = false
            session = nil
            away = nil
        }
    }

    public func sceneBackgrounded() {
        accumulateForeground()
        foregroundSinceMs = nil
        guard signedIn else { return }
        let left = ClientEvent.beginAppBackgrounded(env: deps.journeys)
        away = (left.journey, deps.route())
        deps.record(left.event)
        endSession()
    }

    public func sceneForegrounded() {
        foregroundSinceMs = deps.clock.nowMs()
        guard signedIn else { return }
        let returned = ClientEvent.beginAppForegrounded(env: deps.journeys)
        let left = away
        away = nil
        deps.record(returned.event)
        startSession()
        send(ClientEvent.endAppUsable(journey: returned.journey, usable: true))
        if let left {
            send(
                ClientEvent.endAppUsable(
                    journey: left.journey, usable: true, sameScreen: left.route == deps.route()))
        }
    }

    public func hung(forMs hangMs: Int) {
        worstHangMs = max(worstHangMs, hangMs)
    }

    public func tick() {
        accumulateForeground()
        guard signedIn, foregroundCountedMs >= Self.foregroundHourMs else { return }
        foregroundCountedMs -= Self.foregroundHourMs
        deps.record(ClientEvent.buildForegroundHourCounted(maxHangMs: worstHangMs))
        worstHangMs = 0
    }

    public func frame(durationMs: Double, expectedMs: Double) {
        sampler.add(durationMs: durationMs, expectedMs: expectedMs)
    }

    public func sampleAnimation() {
        guard signedIn, let sample = sampler.take() else { return }
        deps.record(
            ClientEvent.buildAnimationSampled(
                hitchMsPerSecond: sample.hitchMsPerSecond,
                route: EventRouteID(deps.route())))
    }

    private func send(_ event: ClientEvent?) {
        if let event { deps.record(event) }
    }

    private func accumulateForeground() {
        guard let since = foregroundSinceMs else { return }
        let now = deps.clock.nowMs()
        foregroundCountedMs += max(0, now - since)
        foregroundSinceMs = now
    }

    private func startSession() {
        guard signedIn, session == nil else { return }
        sessionCrash = nil
        let started = ClientEvent.beginSessionStarted(env: deps.journeys)
        session = started.journey
        deps.record(started.event)
    }

    private func endSession() {
        guard let ended = session else { return }
        session = nil
        send(
            ClientEvent.endSessionEnded(
                journey: ended, crashed: sessionCrash != nil, crashKind: sessionCrash))
    }

    private func checkDay() {
        let today = deps.today()
        let stored = readDay()
        if let stored, stored.day != today {
            deps.record(
                ClientEvent.buildUserDayEnded(
                    crashed: stored.crash != nil,
                    crashKind: stored.crash.flatMap(EventUserDayEndedCrashKind.init(rawValue:))))
        }
        let current = stored.flatMap { $0.day == today ? $0 : nil } ?? DayRecord(day: today)
        day = current
        save(current)
    }

    private func readDay() -> DayRecord? {
        guard let text = deps.store.read(), let data = text.data(using: .utf8) else { return nil }
        return try? JSONDecoder().decode(DayRecord.self, from: data)
    }

    private func save(_ record: DayRecord) {
        guard let data = try? JSONEncoder().encode(record),
            let text = String(data: data, encoding: .utf8)
        else { return }
        deps.store.write(text)
    }
}

public struct HitchSample: Equatable, Sendable {
    public let hitchMsPerSecond: Double
}

struct HitchSampler {
    private var hitchMs = 0.0
    private var totalMs = 0.0

    mutating func add(durationMs: Double, expectedMs: Double) {
        totalMs += durationMs
        hitchMs += max(0, durationMs - expectedMs)
    }

    mutating func take() -> HitchSample? {
        defer {
            hitchMs = 0
            totalMs = 0
        }
        guard totalMs > 0 else { return nil }
        return HitchSample(hitchMsPerSecond: hitchMs / (totalMs / 1_000))
    }
}
