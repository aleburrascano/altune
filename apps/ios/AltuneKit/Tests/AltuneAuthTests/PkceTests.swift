import AltuneAuth
import AltuneAuthTesting
import Testing

@Suite(.timeLimit(.minutes(1)))
struct PkceTests {
    @Test(
        "the challenge is the base64url SHA-256 of the verifier, with no padding",
        arguments: [
            // RFC 7636, appendix B.
            (
                "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk",
                "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
            ),
            ("abc", "ungWv48Bz-pBQUDeXa4iI7ADYaOWF3qctBD_YfIAFa0"),
            ("", "47DEQpj8HBSa-_TImW-5JCeuQeRkm5NMpJWZG3hSuFU"),
            // A message that fills the first block, so the padding needs a second one.
            (
                "abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq",
                "JI1qYdIGOLjlwCaTDD5gOaM85Flk_yFn9uzt1BnbBsE"
            ),
            (String(repeating: "a", count: 64), "_-BU_nrgy23GXDr5th1SCfQ5hR20PQulmXM33xVGaOs"),
        ]
    )
    func challenge(verifier: String, expected: String) {
        #expect(PkcePair.challenge(for: verifier, hashing: Fixtures.sha256) == expected)
    }

    @Test("the Linux test double keeps the contract the app's CryptoKit adapter keeps")
    func doubleKeepsContract() throws {
        try Sha256DigestContract.verify(Fixtures.sha256)
    }

    @Test("a new pair has a 64-character hex verifier that its challenge matches")
    func freshPair() {
        let pair = PkcePair.make(hashing: Fixtures.sha256)

        #expect(pair.verifier.count == 64)
        #expect(pair.verifier.allSatisfy { $0.isHexDigit && !$0.isUppercase })
        #expect(
            pair.challenge == PkcePair.challenge(for: pair.verifier, hashing: Fixtures.sha256))
    }

    @Test("two pairs differ")
    func pairsDiffer() {
        let first = PkcePair.make(hashing: Fixtures.sha256)
        let second = PkcePair.make(hashing: Fixtures.sha256)

        #expect(first.verifier != second.verifier)
    }
}
