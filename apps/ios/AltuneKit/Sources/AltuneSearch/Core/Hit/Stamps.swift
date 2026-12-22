package struct ReadAsked: Equatable, Sendable {
    package let number: Int

    fileprivate init(number: Int) {
        self.number = number
    }
}

package struct Writing: Sendable {
    fileprivate init() {}
}

@MainActor
package final class ReadClock {
    private var ticks = 0

    package nonisolated init() {}

    package func now() -> ReadAsked {
        ticks += 1
        return ReadAsked(number: ticks)
    }

    package func begin<Key>(_ keys: [Key], in order: inout WriteOrder<Key>) -> Writing {
        for key in keys { order.begin(key) }
        return Writing()
    }
}
