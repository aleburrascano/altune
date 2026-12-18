import AltuneSearch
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

    static func releaseLists(seed: UInt64, count: Int) -> [ReleaseList] {
        var random = Seeded(seed: seed)
        let types: [RecordType] = [.album, .single, .extendedPlay, .compilation, .unknown]
        return (0..<count).map { _ in
            let size = Int.random(in: 0...30, using: &random)
            let picked = (0..<size).map { _ in types.randomElement(using: &random) ?? .album }
            return ReleaseList(types: picked)
        }
    }

    static func favouriteMixes(seed: UInt64, count: Int) -> [FavouriteMix] {
        var random = Seeded(seed: seed)
        let sections: [FavoriteSection?] = FavoriteSection.allCases.map { Optional($0) } + [nil]
        return (0..<count).map { _ in
            let size = Int.random(in: 0...30, using: &random)
            let picked = (0..<size).map { _ in
                sections.randomElement(using: &random).flatMap { $0 }
            }
            return FavouriteMix(sections: picked)
        }
    }

    static func links(seed: UInt64, count: Int) -> [Link] {
        var random = Seeded(seed: seed)
        let schemes = ["http", "https", "HTTPS", "ftp", "javascript", "file", ""]
        let hosts = ["img.altune.test", "a", ""]
        let paths = ["", "/1.jpg", "/a b", "/?q=1"]
        return (0..<count).map { _ in
            Link(
                scheme: schemes.randomElement(using: &random) ?? "",
                host: hosts.randomElement(using: &random) ?? "",
                path: paths.randomElement(using: &random) ?? "")
        }
    }

    static func sourceMixes(seed: UInt64, count: Int) -> [SourceMix] {
        var random = Seeded(seed: seed)
        return (0..<count).map { _ in
            let size = Int.random(in: 0...40, using: &random)
            let hasID = (0..<size).map { _ in Int.random(in: 0..<3, using: &random) != 0 }
            return SourceMix(hasID: hasID)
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

struct ReleaseList: Sendable, CustomTestStringConvertible {
    let types: [RecordType]

    var testDescription: String {
        "\(types.count) releases"
    }
}

struct FavouriteMix: Sendable, CustomTestStringConvertible {
    let sections: [FavoriteSection?]

    var testDescription: String {
        "\(sections.count) favourites, \(sections.filter { $0 == nil }.count) of unknown kind"
    }
}

struct Link: Sendable, CustomTestStringConvertible {
    let scheme: String
    let host: String
    let path: String

    var text: String {
        scheme.isEmpty ? "//\(host)\(path)" : "\(scheme)://\(host)\(path)"
    }

    var isWebLink: Bool {
        ["http", "https"].contains(scheme.lowercased()) && !host.isEmpty
    }

    var testDescription: String {
        "scheme \(scheme.isEmpty ? "none" : scheme), host \(host.isEmpty ? "none" : host)"
    }
}

struct SourceMix: Sendable, CustomTestStringConvertible {
    let hasID: [Bool]

    var testDescription: String {
        "\(hasID.count) sources, \(hasID.filter { !$0 }.count) with no id"
    }
}
