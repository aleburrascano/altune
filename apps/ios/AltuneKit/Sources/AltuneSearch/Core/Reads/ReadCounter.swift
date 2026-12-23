package struct ReadAsked: Equatable, Sendable {
    let number: Int

    fileprivate init(number: Int) {
        self.number = number
    }
}

package struct Writing: Sendable {
    fileprivate init() {}
}

@MainActor
package final class ReadCounter {
    private var ticks = 0
    private var openReads: Set<Int> = []

    package nonisolated init() {}

    package var oldestOpenRead: ReadAsked? {
        openReads.min().map(ReadAsked.init(number:))
    }

    package func read<Result>(_ read: (ReadAsked) async -> Result) async -> Result {
        let asked = ask()
        defer { settle(asked) }
        return await read(asked)
    }

    package func begin<Key>(_ keys: [Key], in order: inout WriteOrder<Key>) -> Writing {
        for key in keys { order.begin(key) }
        return Writing()
    }

    package func land<Key>(_ keys: [Key], in order: inout WriteOrder<Key>) {
        order.land(keys, at: next(), oldestOpenRead: oldestOpenRead)
    }

    private func next() -> ReadAsked {
        ticks += 1
        return ReadAsked(number: ticks)
    }

    private func ask() -> ReadAsked {
        let asked = next()
        openReads.insert(asked.number)
        return asked
    }

    private func settle(_ asked: ReadAsked) {
        openReads.remove(asked.number)
    }
}
