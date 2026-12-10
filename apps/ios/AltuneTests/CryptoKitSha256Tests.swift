import AltuneAuth
import AltuneAuthTesting
import Testing

struct CryptoKitSha256Tests {
    @Test("the CryptoKit adapter keeps every promise the Linux test double keeps")
    func keepsTheDigestContract() throws {
        try Sha256DigestContract.verify(CryptoKitSha256())
    }

    @Test("the CryptoKit adapter and the test double agree on a fresh verifier")
    func agreesWithTheDouble() {
        let pair = PkcePair.make(hashing: CryptoKitSha256())

        #expect(
            pair.challenge
                == PkcePair.challenge(for: pair.verifier, hashing: HandWrittenSha256()))
    }
}
