import AltuneAuth
import AltuneAuthTesting
import Foundation
import Testing

@Suite(.timeLimit(.minutes(1)))
struct LinkCompleterTests {
    private let confirm = LinkIntent.hash(type: .signup, tokenHash: "hash-1")
    private let recovery = LinkIntent.hash(type: .recovery, tokenHash: "hash-2")
    private let google = LinkIntent.code(flow: .oauth, code: "code-1")

    @Test("a confirmation link signs the person in and sends its token hash once")
    func confirmLands() async {
        let rig = Rig()
        let session = Fixtures.session("c")
        await rig.server.replyToVerify(with: .success(session))

        let outcome = await LinkCompleter(auth: rig.service).complete(confirm)

        #expect(outcome == .landed(.signedIn))
        #expect(await rig.storedSession() == session)
        #expect(await rig.server.verifications == [VerifyCall(type: .signup, tokenHash: "hash-1")])
    }

    @Test("a recovery link lands as a recovery, signed in to choose a new password")
    func recoveryLands() async {
        let rig = Rig()
        let session = Fixtures.session("r")
        await rig.server.replyToVerify(with: .success(session))

        let outcome = await LinkCompleter(auth: rig.service).complete(recovery)

        #expect(outcome == .landed(.recovery))
        #expect(await rig.storedSession() == session)
    }

    @Test("a recovery link that carries a code is spent with the stored verifier")
    func recoveryCode() async {
        let rig = Rig(verifier: "verifier-1")
        await rig.server.replyToExchange(with: .success(Fixtures.session()))

        let outcome = await LinkCompleter(auth: rig.service).complete(
            .code(flow: .recovery, code: "code-9"))

        #expect(outcome == .landed(.recovery))
        let expected = [ExchangeCall(code: "code-9", verifier: "verifier-1")]
        #expect(await rig.server.exchanges == expected)
    }

    @Test("a Google code is spent with the stored verifier, which is then gone")
    func googleLands() async {
        let rig = Rig(verifier: "verifier-1")
        let session = Fixtures.session("g")
        await rig.server.replyToExchange(with: .success(session))

        let outcome = await LinkCompleter(auth: rig.service).complete(google)

        #expect(outcome == .landed(.signedIn))
        let expected = [ExchangeCall(code: "code-1", verifier: "verifier-1")]
        #expect(await rig.server.exchanges == expected)
        #expect(await rig.verifiers.verifier == nil)
        #expect(await rig.storedSession() == session)
    }

    @Test("a code with no verifier on this device is refused without asking the server")
    func noVerifier() async {
        let rig = Rig()

        let outcome = await LinkCompleter(auth: rig.service).complete(google)

        #expect(outcome == .refused)
        #expect(await rig.server.exchanges.isEmpty)
    }

    @Test("a server that cannot be reached leaves the code unspent and the verifier kept")
    func unreachableKeepsVerifier() async {
        let rig = Rig(verifier: "verifier-1")
        await rig.server.replyToExchange(with: .failure(.unreachable(message: "offline")))

        let outcome = await LinkCompleter(auth: rig.service).complete(google)

        #expect(outcome == .unreachable)
        #expect(await rig.verifiers.verifier == "verifier-1")
    }

    @Test("a server error leaves the code unspent too")
    func serverErrorKeepsVerifier() async {
        let rig = Rig(verifier: "verifier-1")
        await rig.server.replyToExchange(with: .failure(Fixtures.refused(503)))

        let outcome = await LinkCompleter(auth: rig.service).complete(google)

        #expect(outcome == .unreachable)
        #expect(await rig.verifiers.verifier == "verifier-1")
    }

    @Test("a refused code spends the verifier")
    func refusedSpendsVerifier() async {
        let rig = Rig(verifier: "verifier-1")
        let expired = Fixtures.refused(400, code: "flow_state_expired")
        await rig.server.replyToExchange(with: .failure(expired))

        let outcome = await LinkCompleter(auth: rig.service).complete(google)

        #expect(outcome == .refused)
        #expect(await rig.verifiers.verifier == nil)
        #expect(await rig.storedSession() == nil)
    }

    @Test("two deliveries of one link spend it once, and a later one gets the same answer")
    func spentOnce() async {
        let rig = Rig()
        await rig.server.replyToVerify(with: .success(Fixtures.session()))
        let completer = LinkCompleter(auth: rig.service)

        async let first = completer.complete(confirm)
        async let second = completer.complete(confirm)
        let outcomes = await [first, second]
        let later = await completer.complete(confirm)

        #expect(outcomes == [.landed(.signedIn), .landed(.signedIn)])
        #expect(later == .landed(.signedIn))
        #expect(await rig.server.verifications.count == 1)
    }

    @Test("a link that did not land can be opened again")
    func retryAfterFailure() async {
        let rig = Rig()
        await rig.server.replyToVerify(with: .failure(.unreachable(message: "offline")))
        let completer = LinkCompleter(auth: rig.service)

        let first = await completer.complete(confirm)
        await rig.server.replyToVerify(with: .success(Fixtures.session()))
        let second = await completer.complete(confirm)

        #expect(first == .unreachable)
        #expect(second == .landed(.signedIn))
        #expect(await rig.server.verifications.count == 2)
    }

    @Test("another credential is spent on its own")
    func otherCredential() async {
        let rig = Rig(verifier: "v")
        await rig.server.replyToVerify(with: .success(Fixtures.session()))
        await rig.server.replyToExchange(with: .success(Fixtures.session("g")))
        let completer = LinkCompleter(auth: rig.service)

        let first = await completer.complete(confirm)
        let second = await completer.complete(google)

        #expect(first == .landed(.signedIn))
        #expect(second == .landed(.signedIn))
        #expect(await rig.server.verifications.count == 1)
        #expect(await rig.server.exchanges.count == 1)
    }

    @Test(
        "an email link is refused while someone is signed in, and sends nothing",
        arguments: [
            LinkIntent.hash(type: .signup, tokenHash: "h"),
            LinkIntent.hash(type: .recovery, tokenHash: "h"),
            LinkIntent.code(flow: .confirm, code: "c"),
            LinkIntent.code(flow: .recovery, code: "c"),
        ]
    )
    func refusedWhileSignedIn(intent: LinkIntent) async {
        let rig = Rig(stored: Fixtures.session(), verifier: "v")

        let outcome = await LinkCompleter(auth: rig.service).complete(intent)

        #expect(outcome == .refused)
        #expect(await rig.server.verifications.isEmpty)
        #expect(await rig.server.exchanges.isEmpty)
    }

    @Test("a Google code may replace the session that is held")
    func googleWhileSignedIn() async {
        let rig = Rig(stored: Fixtures.session("old"), verifier: "v")
        let session = Fixtures.session("new")
        await rig.server.replyToExchange(with: .success(session))

        let outcome = await LinkCompleter(auth: rig.service).complete(google)

        #expect(outcome == .landed(.signedIn))
        #expect(await rig.storedSession() == session)
    }

    @Test("a session that cannot be saved is a refusal, not a sign-in")
    func storeCannotSave() async {
        let rig = Rig()
        await rig.server.replyToVerify(with: .success(Fixtures.session()))
        await rig.store.failSaves(with: .unavailable(message: "keychain locked"))

        let outcome = await LinkCompleter(auth: rig.service).complete(confirm)

        #expect(outcome == .refused)
        #expect(await rig.storedSession() == nil)
    }

    @Test(
        "a link with nothing to spend, or an error in it, is refused without a request",
        arguments: [
            LinkIntent.invalid(.noSpendableCredential), .invalid(.typeNotAllowedForPath),
            .refused(errorCode: "otp_expired"),
        ]
    )
    func nothingToSpend(intent: LinkIntent) async {
        let rig = Rig(verifier: "v")

        let outcome = await LinkCompleter(auth: rig.service).complete(intent)

        #expect(outcome == .refused)
        #expect(await rig.server.verifications.isEmpty)
        #expect(await rig.server.exchanges.isEmpty)
    }
}
