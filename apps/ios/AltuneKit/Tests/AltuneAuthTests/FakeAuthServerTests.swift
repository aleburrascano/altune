import AltuneAuth
import AltuneAuthTesting
import Foundation
import Testing

struct FakeAuthServerTests {
    private let session = Session(
        accessToken: "access",
        refreshToken: "refresh",
        expiresAt: Date(timeIntervalSince1970: 1_800_000_000),
        user: AuthUser(id: "user", email: "listener@altune.test")
    )

    @Test("a server that accepts account requests answers every one and hands the session to links")
    func acceptsEveryAccountRequest() async throws {
        let server = FakeAuthServer(acceptingAccountRequestsWith: session)

        let signUp = try await server.signUp(
            email: "a@altune.test", password: "x", challenge: "c", redirectTo: "r")
        try await server.requestPasswordReset(
            email: "a@altune.test", challenge: "c", redirectTo: "r")
        try await server.updatePassword("x", accessToken: "t")
        let verified = try await server.verify(type: .recovery, tokenHash: "h")
        let exchanged = try await server.exchangeCode("code", verifier: "v")

        #expect(signUp == .awaitingConfirmation)
        #expect(verified == session)
        #expect(exchanged == session)
    }
}
