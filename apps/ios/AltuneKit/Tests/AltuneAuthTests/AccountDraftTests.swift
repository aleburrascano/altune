import AltuneAuth
import Testing

@Suite(.timeLimit(.minutes(1)))
struct AccountDraftTests {
    @Test("a sign-up with a good email and matching passwords can be sent, with the email trimmed")
    func signUpReady() {
        let draft = SignUpDraft(email: "  a@altune.test ", password: "Pw1!", confirm: "Pw1!")

        #expect(draft.canSubmit)
        #expect(draft.request()?.email == "a@altune.test")
        #expect(draft.request()?.password == "Pw1!")
    }

    @Test(
        "an email without a name, an @, or a dotted domain is a problem",
        arguments: ["", "plain", "a@b", "@altune.test", "a b@altune.test", "a@@altune.test"]
    )
    func badEmail(email: String) {
        let draft = SignUpDraft(email: email, password: "Pw1!", confirm: "Pw1!")

        #expect(draft.emailProblem == AccountFormText.emailProblem)
        #expect(!draft.canSubmit)
        #expect(RecoveryDraft(email: email).request() == nil)
    }

    @Test("passwords that differ, or an empty confirmation, cannot be sent")
    func confirmMismatch() {
        let different = SignUpDraft(email: "a@altune.test", password: "Pw1!", confirm: "Pw1?")
        let empty = NewPasswordDraft(password: "", confirm: "")

        #expect(different.confirmProblem == AccountFormText.confirmProblem)
        #expect(!different.canSubmit)
        #expect(!empty.canSubmit)
        #expect(NewPasswordDraft(password: "Pw1!", confirm: "").confirmProblem != nil)
    }

    @Test("the client does not judge password strength: the server does")
    func strengthIsTheServers() {
        #expect(NewPasswordDraft(password: "a", confirm: "a").request()?.password == "a")
    }

    @Test("a recovery request carries the trimmed email")
    func recoveryReady() {
        let draft = RecoveryDraft(email: " a@altune.test\n")

        #expect(draft.emailProblem == nil)
        #expect(draft.request()?.email == "a@altune.test")
    }
}
