public protocol Sha256Digest: Sendable {
    func digest(_ bytes: [UInt8]) -> [UInt8]
}
