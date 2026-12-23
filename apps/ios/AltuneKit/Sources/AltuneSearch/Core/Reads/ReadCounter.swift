package struct ReadAsked: Equatable, Sendable {
    let number: Int

    fileprivate init(number: Int) {
        self.number = number
    }
}

package struct Writing: Sendable {
    fileprivate init() {}
}

package struct ReadCounter: Sendable {
    private var ticks = 0
    private var openReads: Set<Int> = []

    package init() {}

    package mutating func next() -> ReadAsked {
        ticks += 1
        return ReadAsked(number: ticks)
    }

    package mutating func ask() -> ReadAsked {
        let asked = next()
        openReads.insert(asked.number)
        return asked
    }

    package mutating func settle(_ asked: ReadAsked) {
        openReads.remove(asked.number)
    }

    package var oldestOpenRead: ReadAsked? {
        openReads.min().map(ReadAsked.init(number:))
    }

    package func begin<Key>(_ keys: [Key], in order: inout WriteOrder<Key>) -> Writing {
        for key in keys { order.begin(key) }
        return Writing()
    }

    package mutating func land<Key>(_ keys: [Key], in order: inout WriteOrder<Key>) {
        order.land(keys, at: next(), oldestOpenRead: oldestOpenRead)
    }
}
