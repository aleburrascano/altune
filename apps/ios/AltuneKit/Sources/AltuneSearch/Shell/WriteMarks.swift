@MainActor
package final class WriteMarks<Key: Hashable & Sendable> {
    private var order: WriteOrder<Key>
    private let readCounter: SharedReadCounter

    package nonisolated init(readCounter: SharedReadCounter) {
        order = WriteOrder()
        self.readCounter = readCounter
    }

    package func write<Result>(_ key: Key, _ body: (Writing) async -> Result) async -> Result {
        await writeAll([key], body)
    }

    func writeAll<Result>(
        _ keys: [Key], _ body: (Writing) async -> Result
    ) async -> Result {
        let writing = readCounter.begin(keys, in: &order)
        let result = await body(writing)
        readCounter.land(keys, in: &order)
        return result
    }

    func answered(by read: ReadAsked, among keys: [Key]) -> [Key] {
        order.answered(by: read, among: keys)
    }

    func shown(listed: Set<Key>, over shown: Set<Key>?, asked read: ReadAsked) -> Set<Key> {
        order.shown(listed: listed, over: shown, asked: read)
    }
}
