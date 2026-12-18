import Testing

struct Seeded: RandomNumberGenerator {
    private var state: UInt64

    init(seed: UInt64) {
        state = seed
    }

    mutating func next() -> UInt64 {
        state &+= 0x9E37_79B9_7F4A_7C15
        var mixed = state
        mixed = (mixed ^ (mixed >> 30)) &* 0xBF58_476D_1CE4_E5B9
        mixed = (mixed ^ (mixed >> 27)) &* 0x94D0_49BB_1331_11EB
        return mixed ^ (mixed >> 31)
    }

    static func queries(seed: UInt64, count: Int) -> [String] {
        var random = Seeded(seed: seed)
        let letters: [String] = ["a", "z", "é", "日", "😀", "Q", "7", "ß"]
        let gaps: [String] = [" ", "  ", "\t", "\n", " \t "]
        return (0..<count).map { _ in
            let words = Int.random(in: 0...45, using: &random)
            var text = Bool.random(using: &random) ? gaps.randomElement(using: &random) ?? "" : ""
            for _ in 0..<words {
                let length = Int.random(in: 1...12, using: &random)
                for _ in 0..<length { text += letters.randomElement(using: &random) ?? "a" }
                text += gaps.randomElement(using: &random) ?? " "
            }
            return text
        }
    }

    static func numbers(seed: UInt64, count: Int, in range: ClosedRange<Int>) -> [Int] {
        var random = Seeded(seed: seed)
        return (0..<count).map { _ in Int.random(in: range, using: &random) }
    }

    static func saveBatches(seed: UInt64, count: Int) -> [SaveBatch] {
        var random = Seeded(seed: seed)
        return (0..<count).map { _ in
            let size = Int.random(in: 1...12, using: &random)
            let failing = Set((1...size).filter { _ in Int.random(in: 0..<3, using: &random) == 0 })
            return SaveBatch(size: size, failing: failing)
        }
    }
}

struct SaveBatch: Sendable, CustomTestStringConvertible {
    let size: Int
    let failing: Set<Int>

    var testDescription: String {
        "\(size) tracks, \(failing.count) failing"
    }
}
