import AltuneAuth
import AltuneAuthTesting
import Testing

struct CapturedRepliesTests {
    @Test(
        "a reply the real server sent signs in on this device",
        arguments: CapturedReplies.Route.allCases)
    func signsIn(by route: CapturedReplies.Route) async throws {
        let server = CapturedReplies.server(json: CapturedReplies.reply(to: route))

        let session = try await CapturedReplies.session(by: route, from: server)

        #expect(session?.user == CapturedReplies.emailUser)
    }

    @Test(
        "a date signs in however many digits of a second the server wrote",
        arguments: ["", ".51", ".510032", ".510032063"])
    func signsInWithAnyFraction(fraction: String) async throws {
        let json = CapturedReplies.passwordReply(
            lastSignInAt: "2026-12-18T21:09:17\(fraction)Z")

        let session = try await CapturedReplies.session(
            by: .password, from: CapturedReplies.server(json: json))

        #expect(session?.user == CapturedReplies.emailUser)
    }

    @Test("the user the real server sends after a password change is read")
    func updatesPassword() async throws {
        let server = CapturedReplies.server(json: CapturedReplies.user)

        try await server.updatePassword("pw", accessToken: "access-1")
    }
}
