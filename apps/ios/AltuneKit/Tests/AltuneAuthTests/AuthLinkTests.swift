import AltuneAuth
import Testing

@Suite(.timeLimit(.minutes(1)))
struct AuthLinkTests {
    private let host = AuthLinkHost.altune

    @Test("redirects name the app's scheme and the path of what the link is for")
    func redirects() {
        #expect(host.redirectURL(for: .oauth) == "altune://auth/callback")
        #expect(host.redirectURL(for: .confirm) == "altune://auth/confirm")
        #expect(host.redirectURL(for: .recovery) == "altune://auth/recovery")
        let beta = AuthLinkHost(scheme: "AltuneBeta")
        #expect(beta.redirectURL(for: .oauth) == "altunebeta://auth/callback")
    }

    @Test("every redirect parses back to its own kind of intent")
    func redirectsRoundTrip() {
        for kind in LinkKind.allCases {
            let url = host.redirectURL(for: kind) + "?code=abc"
            #expect(host.intent(of: url) == .code(flow: kind, code: "abc"))
        }
    }

    @Test("a code in the query is spendable on every path")
    func code() {
        let callback = host.intent(of: "altune://auth/callback?code=c1")
        let shouting = host.intent(of: "ALTUNE://auth/confirm/?code=c2")

        #expect(callback == .code(flow: .oauth, code: "c1"))
        #expect(shouting == .code(flow: .confirm, code: "c2"))
    }

    @Test("a token hash is spendable with a type its path allows")
    func hash() {
        #expect(
            host.intent(of: "altune://auth/recovery#token_hash=h1&type=recovery")
                == .hash(type: .recovery, tokenHash: "h1"))
        #expect(
            host.intent(of: "altune://auth/confirm?token_hash=h2&type=signup")
                == .hash(type: .signup, tokenHash: "h2"))
        #expect(
            host.intent(of: "altune://auth/confirm?token_hash=h3&type=email")
                == .hash(type: .email, tokenHash: "h3"))
    }

    @Test("a type the path does not allow, or none, is not spendable")
    func typeNotAllowed() {
        #expect(
            host.intent(of: "altune://auth/confirm?token_hash=h&type=recovery")
                == .invalid(.typeNotAllowedForPath))
        #expect(
            host.intent(of: "altune://auth/recovery?token_hash=h&type=signup")
                == .invalid(.typeNotAllowedForPath))
        #expect(
            host.intent(of: "altune://auth/recovery?token_hash=h")
                == .invalid(.typeNotAllowedForPath))
    }

    @Test(
        "a link with nothing to spend is invalid",
        arguments: [
            "altune://auth/callback", "altune://auth/callback?token_hash=h&type=signup",
            "altune://auth/confirm?type=signup", "altune://auth/confirm?code=&token_hash=",
        ]
    )
    func nothingToSpend(url: String) {
        #expect(host.intent(of: url) == .invalid(.noSpendableCredential))
    }

    @Test("an error in the link wins over a credential beside it")
    func refused() {
        let both = "altune://auth/confirm?code=c#error=access_denied&error_code=otp_expired"
        #expect(host.intent(of: both) == .refused(errorCode: "otp_expired"))
        #expect(
            host.intent(of: "altune://auth/callback?error=server_error")
                == .refused(errorCode: "server_error"))
        #expect(
            host.intent(of: "altune://auth/callback?error_description=gone")
                == .refused(errorCode: nil))
    }

    @Test("a fragment value wins over a query value of the same name")
    func fragmentWins() {
        let intent = host.intent(of: "altune://auth/callback?code=old#code=new")

        #expect(intent == .code(flow: .oauth, code: "new"))
    }

    @Test("percent-encoding is decoded, and + stays a plus")
    func decoding() {
        let intent = host.intent(of: "altune://auth/callback?code=a%2Bb+c%3D")

        #expect(intent == .code(flow: .oauth, code: "a+b+c="))
    }

    @Test(
        "a URL that is not one of this app's auth links is ignored",
        arguments: [
            "", "https://altune.test/auth/callback?code=c", "altune://other?code=c",
            "altune://auth/unknown?code=c", "altune://auth/callback?code=%zz",
            "altuneX://auth/callback",
        ]
    )
    func ignored(url: String) {
        #expect(host.intent(of: url) == nil)
    }

    @Test("a link over 4096 bytes, or with over 64 parameters, is ignored")
    func bounded() {
        let long = "altune://auth/callback?code=" + String(repeating: "a", count: 4096)
        let many = "altune://auth/callback?" + (0..<65).map { "p\($0)=1" }.joined(separator: "&")
        let rest = (0..<63).map { "p\($0)=1" }.joined(separator: "&")
        let enough = "altune://auth/callback?code=c&" + rest

        #expect(host.intent(of: long) == nil)
        #expect(host.intent(of: many) == nil)
        #expect(host.intent(of: enough) == .code(flow: .oauth, code: "c"))
    }

    @Test("two deliveries of one credential share a key, and nothing spendable has none")
    func credentialKeys() {
        #expect(LinkIntent.code(flow: .oauth, code: "c").credentialKey == "code:c")
        #expect(LinkIntent.hash(type: .signup, tokenHash: "h").credentialKey == "token_hash:h")
        #expect(LinkIntent.invalid(.noSpendableCredential).credentialKey == nil)
        #expect(LinkIntent.refused(errorCode: nil).credentialKey == nil)
    }

    @Test("a refused link is worded from its error code alone, never from what it says")
    func failureWords() {
        let expired = LinkIntent.refused(errorCode: "otp_expired")
        let closed = LinkIntent.refused(errorCode: "signup_disabled")
        let other = LinkIntent.refused(errorCode: "access_denied")
        let hash = LinkIntent.hash(type: .recovery, tokenHash: "h")

        #expect(expired.failureMessage(for: .refused)?.contains("expired") == true)
        #expect(closed.failureMessage(for: .refused) == "Sign-ups are closed right now.")
        #expect(other.failureMessage(for: .refused)?.contains("already been used") == true)
        #expect(hash.failureMessage(for: .refused) == other.failureMessage(for: .refused))
        #expect(hash.failureMessage(for: .unreachable)?.contains("connection") == true)
        #expect(hash.failureMessage(for: .landed(.recovery)) == nil)
    }
}
