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
    private var openReads: Set<Int> = []

    package nonisolated init() {}

    package func now() -> ReadAsked {
        ticks += 1
        return ReadAsked(number: ticks)
    }

    package func ask() -> ReadAsked {
        let asked = now()
        openReads.insert(asked.number)
        return asked
    }

    package func settle(_ asked: ReadAsked) {
        openReads.remove(asked.number)
    }

    package var oldestOpenRead: ReadAsked? {
        openReads.min().map(ReadAsked.init(number:))
    }

    package func begin<Key>(_ keys: [Key], in order: inout WriteOrder<Key>) -> Writing {
        for key in keys { order.begin(key) }
        return Writing()
    }
}
