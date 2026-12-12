import AltuneAuth
import AltuneStrings
import Testing

@Suite(.timeLimit(.minutes(1)))
struct FailureCauseTests {
    @Test(
        "a failure is classed by what the client saw",
        arguments: [
            (
                AuthFailure.refused(status: 400, code: "invalid_credentials", message: ""),
                FailureCause.invalidCredentials
            ),
            (AuthFailure.refused(status: 400, code: "user_banned", message: ""), .lockedOut),
            (AuthFailure.refused(status: 429, code: nil, message: ""), .rateLimited),
            (AuthFailure.refused(status: 503, code: nil, message: ""), .server),
            (AuthFailure.refused(status: 408, code: nil, message: ""), .server),
            (AuthFailure.refused(status: 400, code: "email_not_confirmed", message: ""), .other),
            (AuthFailure.unreachable(message: ""), .network),
            (AuthFailure.weakPassword(message: ""), .other),
            (AuthFailure.storage(message: ""), .other),
        ]
    )
    func classes(failure: AuthFailure, expected: FailureCause) {
        #expect(failure.cause == expected)
    }

    @Test("the words a failure is shown with match its cause and no other")
    func wording() {
        let wrong = AuthFailure.refused(status: 400, code: "invalid_credentials", message: "")
        let offline = AuthFailure.unreachable(message: "")
        #expect(FailureCause.invalidCredentials.isWorded(by: wrong.userMessage))
        #expect(!FailureCause.invalidCredentials.isWorded(by: offline.userMessage))
        #expect(FailureCause.network.isWorded(by: offline.userMessage))
        #expect(!FailureCause.other.isWorded(by: wrong.userMessage))
        #expect(FailureCause.other.isWorded(by: Strings.Account.Auth.Refused.failed))
    }
}
