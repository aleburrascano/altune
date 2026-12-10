import AltuneAuth

/// SHA-256 (FIPS 180-4) for tests on Linux, where CryptoKit is not available. It is a test
/// double, not production crypto: the app hashes with `CryptoKitSha256`, and both must pass
/// `Sha256DigestContract`.
public struct HandWrittenSha256: Sha256Digest {
    public init() {}

    public func digest(_ bytes: [UInt8]) -> [UInt8] {
        Self.hash(bytes)
    }

    private static let blockSize = 64
    private static let lengthOffset = 56

    private static let initialState: [UInt32] = [
        0x6a09_e667, 0xbb67_ae85, 0x3c6e_f372, 0xa54f_f53a,
        0x510e_527f, 0x9b05_688c, 0x1f83_d9ab, 0x5be0_cd19,
    ]

    private static let roundConstants: [UInt32] = [
        0x428a_2f98, 0x7137_4491, 0xb5c0_fbcf, 0xe9b5_dba5, 0x3956_c25b, 0x59f1_11f1,
        0x923f_82a4, 0xab1c_5ed5, 0xd807_aa98, 0x1283_5b01, 0x2431_85be, 0x550c_7dc3,
        0x72be_5d74, 0x80de_b1fe, 0x9bdc_06a7, 0xc19b_f174, 0xe49b_69c1, 0xefbe_4786,
        0x0fc1_9dc6, 0x240c_a1cc, 0x2de9_2c6f, 0x4a74_84aa, 0x5cb0_a9dc, 0x76f9_88da,
        0x983e_5152, 0xa831_c66d, 0xb003_27c8, 0xbf59_7fc7, 0xc6e0_0bf3, 0xd5a7_9147,
        0x06ca_6351, 0x1429_2967, 0x27b7_0a85, 0x2e1b_2138, 0x4d2c_6dfc, 0x5338_0d13,
        0x650a_7354, 0x766a_0abb, 0x81c2_c92e, 0x9272_2c85, 0xa2bf_e8a1, 0xa81a_664b,
        0xc24b_8b70, 0xc76c_51a3, 0xd192_e819, 0xd699_0624, 0xf40e_3585, 0x106a_a070,
        0x19a4_c116, 0x1e37_6c08, 0x2748_774c, 0x34b0_bcb5, 0x391c_0cb3, 0x4ed8_aa4a,
        0x5b9c_ca4f, 0x682e_6ff3, 0x748f_82ee, 0x78a5_636f, 0x84c8_7814, 0x8cc7_0208,
        0x90be_fffa, 0xa450_6ceb, 0xbef9_a3f7, 0xc671_78f2,
    ]

    private static func hash(_ message: [UInt8]) -> [UInt8] {
        var state = initialState
        let bytes = padded(message)
        for start in stride(from: 0, to: bytes.count, by: blockSize) {
            compress(&state, words: schedule(bytes[start..<start + blockSize]))
        }
        return state.flatMap { word in
            [24, 16, 8, 0].map { UInt8(truncatingIfNeeded: word >> UInt32($0)) }
        }
    }

    private static func padded(_ message: [UInt8]) -> [UInt8] {
        var bytes = message
        bytes.append(0x80)
        while bytes.count % blockSize != lengthOffset { bytes.append(0) }
        let bitLength = UInt64(message.count) * 8
        for shift in stride(from: 56, through: 0, by: -8) {
            bytes.append(UInt8(truncatingIfNeeded: bitLength >> UInt64(shift)))
        }
        return bytes
    }

    private static func schedule(_ block: ArraySlice<UInt8>) -> [UInt32] {
        var words = [UInt32](repeating: 0, count: blockSize)
        for index in 0..<16 {
            let start = block.startIndex + index * 4
            words[index] = block[start..<start + 4].reduce(0) { ($0 << 8) | UInt32($1) }
        }
        for index in 16..<blockSize {
            let early = words[index - 15]
            let late = words[index - 2]
            let sigma0 = rotate(early, 7) ^ rotate(early, 18) ^ (early >> 3)
            let sigma1 = rotate(late, 17) ^ rotate(late, 19) ^ (late >> 10)
            words[index] = words[index - 16] &+ sigma0 &+ words[index - 7] &+ sigma1
        }
        return words
    }

    private static func compress(_ state: inout [UInt32], words: [UInt32]) {
        var working = state
        for round in 0..<blockSize {
            let (regA, regE, regH) = (working[0], working[4], working[7])
            let sigma1 = rotate(regE, 6) ^ rotate(regE, 11) ^ rotate(regE, 25)
            let choose = (regE & working[5]) ^ (~regE & working[6])
            let first = regH &+ sigma1 &+ choose &+ roundConstants[round] &+ words[round]
            let sigma0 = rotate(regA, 2) ^ rotate(regA, 13) ^ rotate(regA, 22)
            let majority = (regA & working[1]) ^ (regA & working[2]) ^ (working[1] & working[2])
            let second = sigma0 &+ majority
            working = [
                first &+ second, regA, working[1], working[2],
                working[3] &+ first, regE, working[5], working[6],
            ]
        }
        for index in 0..<state.count { state[index] = state[index] &+ working[index] }
    }

    private static func rotate(_ value: UInt32, _ count: UInt32) -> UInt32 {
        (value >> count) | (value << (32 - count))
    }
}
