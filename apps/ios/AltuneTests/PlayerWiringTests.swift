import AltuneAuth
import AltunePlayback
import AltunePlaybackTesting
import AltunePlayerWiring
import Foundation
import Testing

@testable import Altune

@MainActor
struct PlayerWiringTests {
    @Test("the app is allowed to keep playing in the background")
    func backgroundAudio() {
        let modes = Bundle.main.object(forInfoDictionaryKey: "UIBackgroundModes") as? [String]

        #expect(modes?.contains("audio") == true)
    }

    @Test("the AVPlayer engine behaves as the player's engine port requires")
    func engineContract() throws {
        try PlayerEngineContract.verify { AVPlayerEngine() }
    }

    @Test("signing in, out and restoring map to the session the player and telemetry follow")
    func sessionStand() {
        let user = AuthUser(id: "u-1", email: "a@altune.test")

        #expect(SessionCoordinator.stand(for: .signedIn(user)) == .signedIn(userID: "u-1"))
        #expect(SessionCoordinator.stand(for: .signedOut) == .signedOut)
        #expect(SessionCoordinator.stand(for: .restoring) == .unknown)
        #expect(SessionCoordinator.stand(for: .unavailable(message: "offline")) == .unknown)
    }

    @Test("the player fixture queues three tracks only when asked to")
    func fixturePlayer() {
        let idle = FixturePlayer.make(environment: [:]).0
        let asked = [FixturePlayer.variable: FixturePlayer.playing]
        let playing = FixturePlayer.make(environment: asked).0

        #expect(idle.snapshot.current == nil)
        #expect(playing.snapshot.queue.count == 3)
    }
}
