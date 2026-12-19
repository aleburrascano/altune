import Observation

package struct ReadAsked: Equatable, Sendable {
    package let number: Int

    fileprivate init(number: Int) {
        self.number = number
    }
}

@MainActor private var ticks = 0

@MainActor private func stamp() -> ReadAsked {
    ticks += 1
    return ReadAsked(number: ticks)
}

@MainActor
@Observable
package final class ReadQueue {
    package private(set) var waiting = 0

    @ObservationIgnored private var isReading = false
    @ObservationIgnored private var line: [Int] = []
    @ObservationIgnored private var waiters: [Int: CheckedContinuation<Bool, Never>] = [:]
    @ObservationIgnored private var issued = 0

    package nonisolated init() {}

    @discardableResult
    package func run<Result: SkippedRead>(_ read: (ReadAsked) async -> Result) async -> Result {
        guard await turn() else { return .skipped }
        defer { pass() }
        return await read(stamp())
    }

    private func turn() async -> Bool {
        guard isReading else {
            isReading = true
            return true
        }
        issued += 1
        let place = issued
        waiting += 1
        defer { waiting -= 1 }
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

package struct AskedTicket {
    package let ticket: ReadTicket
    package let asked: ReadAsked
}

extension ReadTickets {
    @MainActor
    package mutating func issue(asking query: String) -> AskedTicket {
        AskedTicket(ticket: issue(for: query), asked: stamp())
    }
}

public struct Writing: Sendable {
    fileprivate init() {}
}

@MainActor
package final class WriteMarks<Key: Hashable & Sendable> {
    private var order: WriteOrder<Key>

    package nonisolated init() {
        order = WriteOrder()
    }

    package func write<Result>(_ key: Key, _ body: (Writing) async -> Result) async -> Result {
        await writeAll([key], body)
    }

    package func writeAll<Result>(
        _ keys: [Key], _ body: (Writing) async -> Result
    ) async -> Result {
        for key in keys { order.begin(key) }
        let result = await body(Writing())
        let landing = stamp()
        for key in keys { order.land(key, at: landing) }
        return result
    }

    package func answered(by read: ReadAsked, among keys: [Key]) -> [Key] {
        order.answered(by: read, among: keys)
    }

    package func shown(listed: Set<Key>, over shown: Set<Key>?, asked read: ReadAsked) -> Set<Key> {
        order.shown(listed: listed, over: shown, asked: read)
    }
}
