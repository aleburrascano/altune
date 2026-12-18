import AltuneAPI
import AltuneAuth
import AltuneAuthTesting
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct CapturedRepliesTests {
    @Test(
        "a reply the real server sent signs in",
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

    @Test("the signed-in user the real server sends is read")
    func readsUser() async throws {
        let client = Client.forServer(
            at: URL(fileURLWithPath: "/"),
            transport: StubTransport(status: 200, json: CapturedReplies.user),
            middlewares: [EnumFallbackMiddleware(rulesByOperation: EnumRules.byOperation)])

        let user = try await client.getAuthV1User(.init()).ok.body.json

        #expect(user.id == CapturedReplies.emailUser.id)
        #expect(user.identities.count == 1)
    }

    @Test("a closed sign-up says so, not that the reply can't be read")
    func closedSignUp() async {
        let server = CapturedReplies.server(status: 422, json: CapturedReplies.signUpDisabled)

        let failure = await #expect(throws: AuthFailure.self) {
            try await server.signUp(
                email: "a@altune.test", password: "pw", challenge: "c", redirectTo: "r")
        }

        #expect(failure?.userMessage(for: .signUp) == "Sign-ups are closed right now.")
    }
}
