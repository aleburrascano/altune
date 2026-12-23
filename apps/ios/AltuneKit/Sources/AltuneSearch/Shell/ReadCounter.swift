@MainActor
package final class ReadCounter {
    private var tally = ReadTally()

    package nonisolated init() {}

    package func next() -> ReadAsked {
        tally.next()
    }

    package func ask() -> ReadAsked {
        tally.ask()
    }

    package func settle(_ asked: ReadAsked) {
        tally.settle(asked)
    }

    package var oldestOpenRead: ReadAsked? {
        tally.oldestOpenRead
    }

    package func read<Result>(_ read: (ReadAsked) async -> Result) async -> Result {
        let asked = ask()
        defer { settle(asked) }
        return await read(asked)
    }

    package func begin<Key>(_ keys: [Key], in order: inout WriteOrder<Key>) -> Writing {
        tally.begin(keys, in: &order)
    }

    package func land<Key>(_ keys: [Key], in order: inout WriteOrder<Key>) {
        order.land(keys, at: next(), oldestOpenRead: oldestOpenRead)
    }
}
