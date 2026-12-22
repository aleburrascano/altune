@MainActor
package final class ReadQueue {
    private var isReading = false
    private var line: [Int] = []
    private var waiters: [Int: CheckedContinuation<Bool, Never>] = [:]
    private var issued = 0
    private let readClock: ReadClock

    package nonisolated init(readClock: ReadClock) {
        self.readClock = readClock
    }

    @discardableResult
    package func run<Result: SkippedRead>(_ read: (ReadAsked) async -> Result) async -> Result {
        guard await turn() else { return .skipped }
        defer { pass() }
        return await readClock.read(read)
    }

    private func turn() async -> Bool {
        guard isReading else {
            isReading = true
            return true
        }
        issued += 1
        let place = issued
        return await withTaskCancellationHandler {
            await withCheckedContinuation { continuation in
                line.append(place)
                waiters[place] = continuation
                if Task.isCancelled { leave(place) }
            }
        } onCancel: {
            Task { @MainActor [weak self] in self?.leave(place) }
        }
    }

    private func leave(_ place: Int) {
        waiters.removeValue(forKey: place)?.resume(returning: false)
    }

    private func pass() {
        while let next = line.first {
            line.removeFirst()
            if let waiter = waiters.removeValue(forKey: next) {
                waiter.resume(returning: true)
                return
            }
        }
        isReading = false
    }
}

@MainActor
package final class WriteMarks<Key: Hashable & Sendable> {
    private var order: WriteOrder<Key>
    private let readClock: ReadClock

    package nonisolated init(readClock: ReadClock) {
        order = WriteOrder()
        self.readClock = readClock
    }

    package func write<Result>(_ key: Key, _ body: (Writing) async -> Result) async -> Result {
        await writeAll([key], body)
    }

    package func writeAll<Result>(
        _ keys: [Key], _ body: (Writing) async -> Result
    ) async -> Result {
        let writing = readClock.begin(keys, in: &order)
        let result = await body(writing)
        readClock.land(keys, in: &order)
        return result
    }

    package func answered(by read: ReadAsked, among keys: [Key]) -> [Key] {
        order.answered(by: read, among: keys)
    }

    package func shown(listed: Set<Key>, over shown: Set<Key>?, asked read: ReadAsked) -> Set<Key> {
        order.shown(listed: listed, over: shown, asked: read)
    }
}
