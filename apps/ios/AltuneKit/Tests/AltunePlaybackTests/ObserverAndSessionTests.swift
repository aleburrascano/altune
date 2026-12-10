import AltunePlayback
import AltunePlaybackTesting
import Foundation
import Testing

@MainActor
@Suite(.timeLimit(.minutes(1)))
struct ObserverAndSessionTests {
    @Test("an observer hears each snapshot that differs, and none that repeats")
    func observer() async {
        let rig = Rig()
        let player = rig.player()
        var heard: [PlayerPhase] = []
        player.observe { heard.append($0.phase) }

        await rig.play(player, ["a"])
        rig.engine.emit(.state(.playing))
        rig.engine.emit(.state(.playing))

        #expect(heard.first == .loading)
        #expect(heard.last == .playing)
        #expect(heard.filter { $0 == .playing }.count == 1)
    }

    @Test("an interruption is read from the session's raw numbers")
    func interruption() {
        #expect(AudioSessionSignals.interruption(typeRaw: 1, optionsRaw: nil) == .began)
        #expect(
            AudioSessionSignals.interruption(typeRaw: 0, optionsRaw: 1)
                == .ended(shouldResume: true))
        #expect(
            AudioSessionSignals.interruption(typeRaw: 0, optionsRaw: 0)
                == .ended(shouldResume: false))
        #expect(
            AudioSessionSignals.interruption(typeRaw: 0, optionsRaw: nil)
                == .ended(shouldResume: false))
        #expect(AudioSessionSignals.interruption(typeRaw: 7, optionsRaw: 1) == nil)
        #expect(AudioSessionSignals.interruption(typeRaw: nil, optionsRaw: 1) == nil)
    }

    @Test("only the output going away is a route change the player acts on")
    func routeChange() {
        #expect(AudioSessionSignals.routeChange(reasonRaw: 2) == .outputRemoved)
        #expect(AudioSessionSignals.routeChange(reasonRaw: 1) == .other)
        #expect(AudioSessionSignals.routeChange(reasonRaw: nil) == .other)
    }
}
