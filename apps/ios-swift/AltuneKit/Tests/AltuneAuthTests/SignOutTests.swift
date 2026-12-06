import AltuneAuth
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct SignOutTests {
    @Test("signing out ends the session on the server and here, and announces it")
    func signsOut() async throws {
        let rig = Rig(stored: Fixtures.session())
        let events = await rig.service.events()

        try await rig.service.signOut()

        #expect(await rig.server.signOutTokens == ["access-u1"])
        #expect(await rig.storedSession() == nil)
        #expect(try await events.firstEvent() == .signedOut)
    }

    @Test("signing out stops the timer that would renew the session")
    func stopsRenewal() async throws {
        let rig = Rig(stored: Fixtures.session())
        _ = await rig.service.currentSession()
        try await rig.clock.waitForSleepers(1)

        try await rig.service.signOut()

        #expect(rig.clock.pendingDeadlines.isEmpty)
    }

    @Test(
        "a server that no longer knows the session counts as signed out",
        arguments: [401, 403, 404]
    )
    func sessionAlreadyGone(status: Int) async throws {
        let rig = Rig(stored: Fixtures.session())
        await rig.server.failSignOut(with: Fixtures.refused(status))

        try await rig.service.signOut()

        #expect(await rig.storedSession() == nil)
    }

    @Test(
        "a failure on the server or the network keeps the session and is returned",
        arguments: [Fixtures.refused(500), AuthFailure.unreachable(message: "offline")]
    )
    func failureKeepsSession(failure: AuthFailure) async {
        let stored = Fixtures.session()
        let rig = Rig(stored: stored)
        await rig.server.failSignOut(with: failure)

        let returned = await #expect(throws: AuthFailure.self) {
            try await rig.service.signOut()
        }

        #expect(returned == failure)
        #expect(await rig.storedSession() == stored)
    }

    @Test("signing out with nobody signed in sends no request")
    func nobodySignedIn() async throws {
        let rig = Rig()

        try await rig.service.signOut()

        #expect(await rig.server.signOutTokens.isEmpty)
    }

    @Test("a session that cannot be renewed right now cannot be signed out either, and says so")
    func unavailableSession() async {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: 30))
        await rig.server.replyToRefreshes(with: [.failure(.unreachable(message: "offline"))])

        let returned = await #expect(throws: AuthFailure.self) {
            try await rig.service.signOut()
        }

        #expect(returned == .unreachable(message: "offline"))
        #expect(await rig.server.signOutTokens.isEmpty)
    }
}
