package struct ReadAsked: Equatable, Sendable {
    package let number: Int

    fileprivate init(number: Int) {
        self.number = number
    }
}

public struct Writing: Sendable {
    fileprivate init() {}
}

@MainActor
package enum ReadClock {
    private static var ticks = 0

    package static func now() -> ReadAsked {
        ticks += 1
        return ReadAsked(number: ticks)
    }
}

extension WriteOrder {
    package mutating func begin(_ keys: [Key]) -> Writing {
        for key in keys { begin(key) }
        return Writing()
    }
}
