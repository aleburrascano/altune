private struct ReadSite: Hashable {
    let fileID: String
    let line: Int
    let column: Int
    let subject: AnyHashable?
}

@MainActor
package final class ReadQueue {
    private var waitingLine = ReadLine<ReadSite>()
    private var waiters: [Int: CheckedContinuation<Bool, Never>] = [:]
    private let readClock: ReadClock

    package nonisolated init(readClock: ReadClock) {
        self.readClock = readClock
    }

    @discardableResult
    package func run<Result: SkippedRead>(
        about subject: AnyHashable? = nil,
        fileID: String = #fileID,
        line: Int = #line,
        column: Int = #column,
        _ read: (ReadAsked) async -> Result
    ) async -> Result {
        let site = ReadSite(fileID: fileID, line: line, column: column, subject: subject)
        if case .waits(let member) = waitingLine.ask(at: site), await !turn(of: member) {
            return .skipped
        }
        let result = await readClock.read(read)
        pass(cancelled: Task.isCancelled)
        return result
    }

    private func turn(of member: Int) async -> Bool {
        await withTaskCancellationHandler {
            await withCheckedContinuation { continuation in
                waiters[member] = continuation
                if Task.isCancelled { leave(member) }
            }
        } onCancel: {
            Task { @MainActor [weak self] in self?.leave(member) }
        }
    }

    private func leave(_ member: Int) {
        waitingLine.leave(member)
        waiters.removeValue(forKey: member)?.resume(returning: false)
    }

    private func pass(cancelled: Bool) {
        let handOff = waitingLine.endRead(cancelled: cancelled)
        for member in handOff.ending {
            waiters.removeValue(forKey: member)?.resume(returning: false)
        }
        guard let next = handOff.next else { return }
        waiters.removeValue(forKey: next)?.resume(returning: true)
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
