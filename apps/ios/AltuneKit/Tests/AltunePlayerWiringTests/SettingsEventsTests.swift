import AltuneLibrary
import AltunePlayerWiring
import AltuneShared
import AltuneTelemetry
import Foundation
import Testing

private final class SteppedClock: MonotonicClock, @unchecked Sendable {
    var now = 1_000

    func nowMs() -> Int { now }
}

@Suite(.timeLimit(.minutes(1)))
struct SettingsEventsTests {
    private let clock = SteppedClock()

    private var env: JourneyEnv {
        JourneyEnv(clock: clock, newCorrelationID: { "journey-1" })
    }

    @Test("[settings.history.clear] a cleared history ends the journey of the confirmation")
    func historyCleared() throws {
        let started = ClientEvent.beginClearHistoryConfirmed(env: env)
        clock.now += 300

        let ended = try #require(
            SettingsEvents.historyCleared(started.journey, report: .cleared))

        #expect(started.event.type == .clearHistoryConfirmed)
        #expect(ended.type == .historyClearFinished)
        #expect(ended.correlationID == "journey-1")
        #expect(
            ended.payload == ["outcome": .string("cleared"), "elapsed_ms": .int(300)])
    }

    @Test(
        "[settings.history.clear] a failed clear says why, and a clear that never ran sends nothing"
    )
    func historyFailed() throws {
        let started = ClientEvent.beginClearHistoryConfirmed(env: env)
        #expect(SettingsEvents.historyCleared(started.journey, report: nil) == nil)

        let ended = try #require(
            SettingsEvents.historyCleared(started.journey, report: .failed(.network)))

        #expect(ended.payload?["outcome"] == .string("failed"))
        #expect(ended.payload?["failure_cause"] == .string("network"))
    }

    @Test(
        "[settings.backfill.run] the rebuild reports what it updated and scanned, or that it failed"
    )
    func backfilled() throws {
        let rerun = ClientEvent.beginBackfillTapped(env: env, rerun: true)
        #expect(rerun.event.payload == ["rerun": .bool(true)])
        clock.now += 90

        let done = try #require(
            SettingsEvents.backfilled(
                rerun.journey, report: .backfilled(updated: 4, scanned: 120)))
        #expect(done.type == .backfillFinished)
        #expect(
            done.payload == [
                "outcome": .string("done"), "updated": .int(4), "scanned": .int(120),
                "elapsed_ms": .int(90),
            ])

        let again = ClientEvent.beginBackfillTapped(env: env)
        let failed = try #require(
            SettingsEvents.backfilled(again.journey, report: .failed(.server)))
        #expect(failed.payload?["outcome"] == .string("failed"))
    }

    @Test("[offline-downloads.remove-all.confirm] the result ends the journey of the confirmation")
    func downloadsRemoved() throws {
        let started = ClientEvent.beginRemoveDownloadsConfirmed(env: env)
        clock.now += 250

        let shown = try #require(
            SettingsEvents.downloadsRemoved(started.journey, matchesUsage: true))

        #expect(started.event.type == .removeDownloadsConfirmed)
        #expect(shown.type == .removeResultShown)
        #expect(shown.correlationID == "journey-1")
        #expect(
            shown.payload == ["result_matches_usage": .bool(true), "elapsed_ms": .int(250)])
        #expect(SettingsEvents.downloadsRemoved(started.journey, matchesUsage: true) == nil)
    }

    @Test("[settings.sign-out.tap] signing out records the action by its catalog name")
    func signOut() {
        let event = ClientEvent.buildActionPerformed(action: .settingsSignOutTap)
        #expect(event.type == .actionPerformed)
        #expect(event.payload == ["action": .string("settings.sign-out.tap")])
    }

    @Test("[settings.theme.pick] picking a theme records the action by its catalog name")
    func themePick() {
        let event = ClientEvent.buildActionPerformed(action: .settingsThemePick)
        #expect(event.payload == ["action": .string("settings.theme.pick")])
    }
}
