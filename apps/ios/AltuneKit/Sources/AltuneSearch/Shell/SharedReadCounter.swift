@MainActor
package final class SharedReadCounter {
    private var counter = ReadCounter()

    package nonisolated init() {}

    package func next() -> ReadAsked {
        counter.next()
    }

    package func ask() -> ReadAsked {
        counter.ask()
    }

    package func settle(_ asked: ReadAsked) {
        counter.settle(asked)
    }

    package var oldestOpenRead: ReadAsked? {
        counter.oldestOpenRead
    }

    package func read<Result>(_ read: (ReadAsked) async -> Result) async -> Result {
        let asked = ask()
        defer { settle(asked) }
        return await read(asked)
    }

    package func begin<Key>(_ keys: [Key], in order: inout WriteOrder<Key>) -> Writing {
        counter.begin(keys, in: &order)
    }

    package func land<Key>(_ keys: [Key], in order: inout WriteOrder<Key>) {
        counter.land(keys, in: &order)
    }
}
