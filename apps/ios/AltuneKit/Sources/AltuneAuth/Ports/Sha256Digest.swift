/// SHA-256, which PKCE needs. Production code uses the platform's vetted implementation
/// (`CryptoKitSha256`); tests on Linux, where CryptoKit does not exist, inject a double.
public protocol Sha256Digest: Sendable {
    func digest(_ bytes: [UInt8]) -> [UInt8]
}
