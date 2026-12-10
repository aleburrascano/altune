import AltuneAuth

public struct Sha256DigestContractViolation: Error, CustomStringConvertible {
    public let description: String
}

/// What every `Sha256Digest` must do: the FIPS 180-4 vectors, and the PKCE challenge of the
/// RFC 7636 appendix B verifier. The app's CryptoKit adapter and the Linux double both run it.
public enum Sha256DigestContract {
    private static let verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
    private static let challenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"

    private static let vectors: [(message: String, hex: String)] = [
        ("", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
        ("abc", "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"),
        (
            "abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq",
            "248d6a61d20638b8e5c026930c3e6039a33ce45964ff2167f6ecedd419db06c1"
        ),
        (
            String(repeating: "a", count: 64),
            "ffe054fe7ae0cb6dc65c3af9b61d5209f439851db43d0ba5997337df154668eb"
        ),
        (
            String(repeating: "a", count: 1000),
            "41edece42d63e8d9bf515a9ba6932e1c20cbc9f5a5d134645adb5db1b9737ea3"
        ),
        (verifier, "13d31e961a1ad8ec2f16b10c4c982e0876a878ad6df144566ee1894acb70f9c3"),
    ]

    public static func verify(_ sha256: any Sha256Digest) throws {
        for (message, expected) in vectors {
            let actual = sha256.digest(Array(message.utf8)).map { hex($0) }.joined()
            guard actual == expected else {
                throw Sha256DigestContractViolation(
                    description: "SHA-256 of \(message.count) bytes was \(actual), not \(expected)")
            }
        }
        let actual = PkcePair.challenge(for: verifier, hashing: sha256)
        guard actual == challenge else {
            throw Sha256DigestContractViolation(
                description: "the RFC 7636 challenge was \(actual), not \(challenge)")
        }
    }

    private static func hex(_ byte: UInt8) -> String {
        let digits = Array("0123456789abcdef")
        return String([digits[Int(byte >> 4)], digits[Int(byte & 0x0f)]])
    }
}
