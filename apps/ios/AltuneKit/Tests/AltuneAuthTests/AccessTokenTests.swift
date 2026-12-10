import AltuneAuth
import AltuneShared
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct AccessTokenTests {
    @Test("the access token is the signed-in session's")
    func signedIn() async {
        let rig = Rig(stored: Fixtures.session())

        #expect(await rig.service.accessToken() == "access-u1")
        #expect(await rig.server.refreshTokens.isEmpty)
    }

    @Test("a session that is about to expire is renewed before its token is handed out")
    func renewsFirst() async {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: 30))
        await rig.server.replyToRefreshes(with: [.success(Fixtures.session("new"))])

        #expect(await rig.service.accessToken() == "access-new")
    }

    @Test("nobody signed in has no token")
    func signedOut() async {
        let rig = Rig()

        #expect(await rig.service.accessToken() == nil)
    }

    @Test("a renewal the server could not answer hands out no token, so the request is refused")
    func renewalUnavailable() async {
        let rig = Rig(stored: Fixtures.session("old", lifetimeSeconds: 30))
        await rig.server.replyToRefreshes(with: [.failure(Fixtures.refused(503))])

        #expect(await rig.service.accessToken() == nil)
    }

    @Test("a store that cannot be read hands out no token")
    func storeUnavailable() async {
        let rig = Rig(stored: Fixtures.session())
        await rig.store.failLoads(with: .unavailable(message: "keychain locked"))

        #expect(await rig.service.accessToken() == nil)
    }

    @Test("the service is usable wherever an access token source is asked for")
    func isATokenSource() async {
        let rig = Rig(stored: Fixtures.session())
        let source: any AccessTokenSource = rig.service

        #expect(await source.accessToken() == "access-u1")
    }
}
