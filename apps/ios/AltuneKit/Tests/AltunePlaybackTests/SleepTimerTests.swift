import AltunePlayback
import AltunePlaybackTesting
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct SleepTimerTests {
    private func playing(_ rig: Rig) async -> PlayerController {
        let player = rig.player()
        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        return player
    }

    @Test("the minutes left count down once a minute, then playback pauses and the timer ends")
    func countsDown() async {
        let rig = Rig()
        let player = await playing(rig)

        player.startSleep(minutes: 15)
        #expect(player.snapshot.sleepMinutesLeft == 15)
        rig.time.advance(byMs: 60_000)
        #expect(player.snapshot.sleepMinutesLeft == 14)
        rig.time.advance(byMs: 13 * 60_000)
        #expect(player.snapshot.sleepMinutesLeft == 1)
        #expect(player.snapshot.phase == .playing)

        rig.time.advance(byMs: 60_000)
        #expect(player.snapshot.sleepMinutesLeft == nil)
        #expect(player.snapshot.phase == .paused)
        #expect(rig.engine.count(of: .pause) == 1)
    }

    @Test("starting again replaces the timer, and cancel ends it without pausing")
    func replaceAndCancel() async {
        let rig = Rig()
        let player = await playing(rig)
        player.startSleep(minutes: 15)
        rig.time.advance(byMs: 5 * 60_000)
        player.startSleep(minutes: 30)
        #expect(player.snapshot.sleepMinutesLeft == 30)

        player.cancelSleep()
        #expect(player.snapshot.sleepMinutesLeft == nil)
        rig.time.advance(byMs: 60 * 60_000)
        #expect(player.snapshot.phase == .playing)
    }

    @Test("a length the app does not offer is ignored")
    func notOffered() async {
        let rig = Rig()
        let player = await playing(rig)
        player.startSleep(minutes: 20)
        #expect(player.snapshot.sleepMinutesLeft == nil)
        player.startSleep(minutes: 0)
        #expect(player.snapshot.sleepMinutesLeft == nil)
    }

    @Test("the timer wakes only when the minutes left change")
    func fewWakeups() async {
        let rig = Rig()
        let player = await playing(rig)
        player.startSleep(minutes: 15)
        rig.time.advance(byMs: 90_000)
        #expect(rig.time.requestedDelays.filter { $0 == 60_000 }.count >= 2)
        #expect(rig.time.pending <= 2)
    }
}
