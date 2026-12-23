private struct ReadSite: Hashable {
    let fileID: String
    let line: Int
    let column: Int
    let subject: AnyHashable?
}

@MainActor
final class ReadQueue {
    private var waitingLine = ReadLine<ReadSite>()
    private var waiters: [Int: CheckedContinuation<ReadTurn, Never>] = [:]
    private let readClock: ReadClock

    nonisolated init(readClock: ReadClock) {
        self.readClock = readClock
    }

    @discardableResult
    func run<Result: SkippedRead & Sendable>(
        about subject: AnyHashable? = nil,
        fileID: String = #fileID,
        line: Int = #line,
        column: Int = #column,
        _ read: (ReadAsked) async -> Result
    ) async -> Result {
        let site = ReadSite(fileID: fileID, line: line, column: column, subject: subject)
        let place = waitingLine.ask(at: site)
        if case .waits(let member) = place, let ended: Result = await turn(of: member).ended() {
            return ended
        }
        let result = await readClock.read(read)
        pass(cancelled: Task.isCancelled, answer: result)
        return result
    }

    private func turn(of member: Int) async -> ReadTurn {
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
        waiters.removeValue(forKey: member)?.resume(returning: .left)
    }

    private func pass(cancelled: Bool, answer: any Sendable) {
        let handOff = waitingLine.endRead(cancelled: cancelled)
        for member in handOff.ending {
            waiters.removeValue(forKey: member)?.resume(returning: .answered(answer))
        }
        guard let next = handOff.next else { return }
        waiters.removeValue(forKey: next)?.resume(returning: .reads)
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

    func writeAll<Result>(
        _ keys: [Key], _ body: (Writing) async -> Result
    ) async -> Result {
        let writing = readClock.begin(keys, in: &order)
        let result = await body(writing)
        readClock.land(keys, in: &order)
        return result
    }

    func answered(by read: ReadAsked, among keys: [Key]) -> [Key] {
        order.answered(by: read, among: keys)
    }

    func shown(listed: Set<Key>, over shown: Set<Key>?, asked read: ReadAsked) -> Set<Key> {
        order.shown(listed: listed, over: shown, asked: read)
    }
}
