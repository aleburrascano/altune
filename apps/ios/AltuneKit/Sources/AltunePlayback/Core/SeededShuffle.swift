/// The shuffle every client shares: mulberry32 draws and one Fisher-Yates swap loop, all on
/// 32-bit unsigned integers, so the same seed gives the same order on every platform. The
/// algorithm is written out in `packages/test-cases/playback/README.md`.
enum SeededShuffle {
    private static let increment: UInt32 = 0x6D2B_79F5
    private static let firstShift: UInt32 = 15
    private static let secondShift: UInt32 = 7
    private static let thirdShift: UInt32 = 14
    private static let secondOr: UInt32 = 61
    private static let range: UInt64 = 1 << 32

    struct Generator {
        private var state: UInt32

        init(seed: UInt32) {
            state = seed
        }

        mutating func next() -> UInt32 {
            state = state &+ SeededShuffle.increment
            let first = (state ^ (state >> SeededShuffle.firstShift)) &* (state | 1)
            let product =
                (first ^ (first >> SeededShuffle.secondShift)) &* (first | SeededShuffle.secondOr)
            let second = (first &+ product) ^ first
            return second ^ (second >> SeededShuffle.thirdShift)
        }
    }

    static func shuffled(_ keys: [String], seed: UInt32) -> [String] {
        var generator = Generator(seed: seed)
        var result = keys
        for index in stride(from: result.count - 1, to: 0, by: -1) {
            let other = Int(UInt64(generator.next()) * UInt64(index + 1) / range)
            result.swapAt(index, other)
        }
        return result
    }
}
