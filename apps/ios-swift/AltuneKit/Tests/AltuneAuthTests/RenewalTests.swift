import AltuneAuth
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct RenewalTests {
    @Test("a fresh stored session is returned without asking the server")
    func freshSessionNeedsNoRequest() async {
        let session = Fixtures.session()
        let rig = Rig(stored: session)

        let read = await rig.service.currentSession()

        #expect(read == .signedIn(session))
        #expect(await rig.server.refreshTokens.isEmpty)
    }

    @Test("nothing stored means signed out, without a request")
    func nothingStored() async {
        let rig = Rig()

        let read = await rig.service.currentSession()

        #expect(read == .signedOut(refusal: nil))
        #expect(await rig.server.refreshTokens.isEmpty)
    }

    @Test("a stored value that cannot be read is cleared and counts as signed out")
    func unreadableStoredValue() async throws {
        let rig = Rig(stored: Fixtures.session())
        await rig.store.failLoads(with: .unreadable)
        let events = await rig.service.events()

        let read = await rig.service.currentSession()

        #expect(read == .signedOut(refusal: nil))
        #expect(try await events.firstEvent() == .signedOut)
    }

    @Test("a store that cannot be read right now is reported, never read as signed out")
    func unavailableStore() async {
        let rig = Rig(stored: Fixtures.session())
        await rig.store.failLoads(with: .unavailable(message: "keychain locked"))

        let read = await rig.service.currentSession()

        #expect(read == .unavailable(.storage(message: "keychain locked")))
    }

    @Test("an expiring session is renewed with its refresh token and announced")
    func renewsExpiringSession() async throws {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: 30))
        let renewed = Fixtures.session("new")
        await rig.server.replyToRefreshes(with: [.success(renewed)])
        let events = await rig.service.events()

        let read = await rig.service.currentSession()

        #expect(read == .signedIn(renewed))
        #expect(await rig.server.refreshTokens == ["refresh-old"])
        #expect(await rig.storedSession() == renewed)
        #expect(try await events.firstEvent() == .tokenRefreshed(renewed))
    }

    @Test(
        "a session is fresh until 90 seconds before it expires",
        arguments: [
            (secondsLeft: 91.0, renewed: false),
            (secondsLeft: 90.0, renewed: true),
            (secondsLeft: 89.0, renewed: true),
            (secondsLeft: -5.0, renewed: true),
        ]
    )
    func ninetySecondMargin(secondsLeft: TimeInterval, renewed: Bool) async {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: secondsLeft))
        await rig.server.replyToRefreshes(with: [.success(Fixtures.session("new"))])

        _ = await rig.service.currentSession()

        #expect(await rig.server.refreshTokens.isEmpty == !renewed)
    }

    @Test("callers that ask at the same moment share one renewal")
    func singleFlight() async throws {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: 30))
        let renewed = Fixtures.session("new")
        await rig.server.replyToRefreshes(with: [.success(renewed)])
        await rig.server.holdRefreshes()

        async let first = rig.service.currentSession()
        async let second = rig.service.currentSession()
        try await rig.server.waitForRefreshCalls(1)
        await rig.server.releaseRefreshes()
        let reads = await [first, second]

        #expect(reads == [.signedIn(renewed), .signedIn(renewed)])
        #expect(await rig.server.refreshTokens == ["refresh-old"])
    }

    @Test(
        "a refusal that is not a 5xx, 408 or 429 ends the session for good",
        arguments: [400, 401, 403, 404, 409]
    )
    func definitiveRefusal(status: Int) async throws {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: 30))
        let refusal = Fixtures.refused(status, code: "refresh_token_not_found")
        await rig.server.replyToRefreshes(with: [.failure(refusal)])
        let events = await rig.service.events()

        let read = await rig.service.currentSession()

        #expect(read == .signedOut(refusal: refusal))
        #expect(await rig.storedSession() == nil)
        #expect(try await events.firstEvent() == .signedOut)
    }

    @Test(
        "a failure that may pass keeps the session and tries again in 30 seconds",
        arguments: [
            Fixtures.refused(408),
            Fixtures.refused(429),
            Fixtures.refused(500),
            Fixtures.refused(503),
            AuthFailure.unreachable(message: "offline"),
        ]
    )
    func transientFailure(failure: AuthFailure) async throws {
        let stored = Fixtures.session("old", lifetimeSeconds: 30)
        let rig = Rig(stored: stored)
        await rig.server.replyToRefreshes(with: [.failure(failure)])

        let read = await rig.service.currentSession()

        #expect(read == .unavailable(failure))
        #expect(await rig.storedSession() == stored)
        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines == [Fixtures.start.addingTimeInterval(30)])
    }

    @Test("after the server was unavailable the renewal runs again, so nobody stays stuck")
    func retriesAfterUnavailable() async throws {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: 30))
        let renewed = Fixtures.session("new")
        let unavailable = Fixtures.refused(503)
        await rig.server.replyToRefreshes(with: [.failure(unavailable), .success(renewed)])
        _ = await rig.service.currentSession()
        try await rig.clock.waitForSleepers(1)

        rig.clock.advance(by: Fixtures.retrySeconds)
        try await rig.server.waitForRefreshCalls(2)
        let read = await rig.service.currentSession()

        #expect(read == .signedIn(renewed))
        #expect(await rig.storedSession() == renewed)
    }

    @Test("a session that lasts an hour renews on its own at 59 minutes 30 seconds")
    func renewsByItself() async throws {
        let rig = Rig(stored: Fixtures.session("old"))
        await rig.server.replyToRefreshes(with: [.success(Fixtures.session("new"))])
        _ = await rig.service.currentSession()
        try await rig.clock.waitForSleepers(1)
        let renewAt = Fixtures.start.addingTimeInterval(
            Fixtures.hourSeconds - Fixtures.renewalMarginSeconds)
        #expect(rig.clock.pendingDeadlines == [renewAt])

        rig.clock.advance(by: Fixtures.hourSeconds - Fixtures.renewalMarginSeconds)
        try await rig.server.waitForRefreshCalls(1)

        #expect(await rig.server.refreshTokens == ["refresh-old"])
    }

    @Test("a session that is nearly due still waits 30 seconds before the timer renews it")
    func timerNeverFiresSoonerThanThirtySeconds() async throws {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: 100))

        _ = await rig.service.currentSession()

        try await rig.clock.waitForSleepers(1)
        #expect(rig.clock.pendingDeadlines == [Fixtures.start.addingTimeInterval(30)])
    }

    @Test("a sign-out that finished while a renewal was in flight is not undone")
    func signOutDuringRenewal() async throws {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: 30))
        await rig.server.replyToRefreshes(with: [.success(Fixtures.session("new"))])
        await rig.server.holdRefreshes()
        async let read = rig.service.currentSession()
        try await rig.server.waitForRefreshCalls(1)

        try await rig.store.clear()
        await rig.server.releaseRefreshes()

        #expect(await read == .signedOut(refusal: nil))
        #expect(await rig.storedSession() == nil)
    }

    @Test("a newer session wins over a renewal of the previous one that was refused for good")
    func newerSessionWins() async throws {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: 30))
        let newer = Fixtures.session("newer")
        await rig.server.replyToRefreshes(with: [.failure(Fixtures.refused(400))])
        await rig.server.holdRefreshes()
        async let read = rig.service.currentSession()
        try await rig.server.waitForRefreshCalls(1)

        try await rig.store.save(newer)
        await rig.server.releaseRefreshes()

        #expect(await read == .signedIn(newer))
        #expect(await rig.storedSession() == newer)
    }
}
