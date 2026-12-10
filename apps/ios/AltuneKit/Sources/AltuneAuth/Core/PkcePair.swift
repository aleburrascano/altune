import Foundation

/// One PKCE round trip: the server gets `challenge` now and `verifier` when the code is spent.
public struct PkcePair: Equatable, Sendable {
    public let verifier: String
    public let challenge: String

    private static let verifierByteCount = 32

    public static func make(hashing sha256: any Sha256Digest) -> PkcePair {
        var generator = SystemRandomNumberGenerator()
        return make(hashing: sha256, using: &generator)
    }

    public static func make(
        hashing sha256: any Sha256Digest,
        using generator: inout some RandomNumberGenerator
    ) -> PkcePair {
        var verifier = ""
        for _ in 0..<verifierByteCount {
            verifier += String(format: "%02x", UInt8.random(in: .min ... .max, using: &generator))
        }
        return PkcePair(verifier: verifier, challenge: challenge(for: verifier, hashing: sha256))
    }

    /// The S256 challenge: base64url, no padding, of the SHA-256 of the verifier.
    public static func challenge(for verifier: String, hashing sha256: any Sha256Digest) -> String {
        let digest = sha256.digest(Array(verifier.utf8))
        return Data(digest).base64EncodedString()
            .replacingOccurrences(of: "+", with: "-")
            .replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: "=", with: "")
    }
}
