import AltuneAuth
import AltuneStrings
import Testing

@Suite(.timeLimit(.minutes(1)))
struct WeakPasswordReasonTests {
    @Test("a known code has its own line")
    func knownCodes() {
        #expect(WeakPasswordReason.line(for: "length") == Strings.Account.WeakPassword.Length.body)
        #expect(
            WeakPasswordReason.line(for: "characters")
                == Strings.Account.WeakPassword.Characters.body)
    }

    @Test("an unknown code is named as plain text")
    func unknownCode() {
        let line = WeakPasswordReason.line(for: "<b>pwned</b>")

        #expect(line == Strings.Account.WeakPassword.Unknown.body(code: "<b>pwned</b>"))
        #expect(line.contains("<b>pwned</b>"))
    }

    @Test("one line per reason, in the order the server sent")
    func linesInOrder() {
        #expect(
            WeakPasswordReason.lines(for: ["characters", "length", "novel"]) == [
                Strings.Account.WeakPassword.Characters.body,
                Strings.Account.WeakPassword.Length.body,
                Strings.Account.WeakPassword.Unknown.body(code: "novel"),
            ])
    }

    @Test("no reasons gives no lines and the message keeps the general requirements")
    func emptyReasons() {
        #expect(WeakPasswordReason.lines(for: []).isEmpty)
        let message = AuthFailure.weakPassword(message: "x", reasons: []).userMessage
        #expect(
            message
                == Strings.Account.Auth.WeakPassword.failed(
                    requirements: Strings.Account.PasswordRequirements.body))
    }

    @Test(
        "the failure message is the title then one line per reason",
        arguments: [AccountAction.signUp, .updatePassword]
    )
    func messageLines(action: AccountAction) {
        let failure = AuthFailure.weakPassword(message: "x", reasons: ["length", "characters"])

        let lines = failure.userMessage(for: action).split(separator: "\n").map(String.init)

        #expect(
            lines == [
                Strings.Account.WeakPassword.title,
                Strings.Account.WeakPassword.Length.body,
                Strings.Account.WeakPassword.Characters.body,
            ])
    }
}
