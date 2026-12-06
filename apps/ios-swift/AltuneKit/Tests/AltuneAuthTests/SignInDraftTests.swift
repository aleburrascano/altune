import AltuneAuth
import Testing

struct SignInDraftTests {
    @Test("an empty form cannot be submitted")
    func emptyFormCannotSubmit() {
        #expect(SignInDraft().canSubmit == false)
        #expect(SignInDraft().request() == nil)
    }

    @Test("an email of only spaces cannot be submitted")
    func blankEmailCannotSubmit() {
        let draft = SignInDraft(email: "   ", password: "secret")

        #expect(draft.request() == nil)
    }

    @Test("a missing password cannot be submitted")
    func missingPasswordCannotSubmit() {
        let draft = SignInDraft(email: "a@altune.test", password: "")

        #expect(draft.canSubmit == false)
    }

    @Test("the request carries the trimmed email and the password exactly as typed")
    func requestIsTrimmedEmailAndRawPassword() {
        let draft = SignInDraft(email: "  a@altune.test \n", password: " pass word ")

        let request = draft.request()

        #expect(request?.email == "a@altune.test")
        #expect(request?.password == " pass word ")
    }
}
