import Observation

@MainActor
@Observable
package final class ReadQueue {
    package private(set) var waiting = 0

    @ObservationIgnored private var isReading = false
    @ObservationIgnored private var line: [Int] = []
    @ObservationIgnored private var waiters: [Int: CheckedContinuation<Bool, Never>] = [:]
    @ObservationIgnored private var issued = 0
    @ObservationIgnored private let readClock: ReadClock

    package nonisolated init(readClock: ReadClock) {
        self.readClock = readClock
    }

    @discardableResult
    package func run<Result: SkippedRead>(_ read: (ReadAsked) async -> Result) async -> Result {
        guard await turn() else { return .skipped }
        defer { pass() }
        let asked = readClock.ask()
        defer { readClock.settle(asked) }
        return await read(asked)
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
    package mutating func issue(asking query: String, readClock: ReadClock) -> AskedTicket {
        AskedTicket(ticket: issue(for: query), asked: readClock.ask())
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
        let landing = readClock.now()
        for key in keys { order.land(key, at: landing) }
        order.forgetLandings(notAfter: readClock.oldestOpenRead)
        return result
    }

    package var landings: Int {
        order.landings
    }

    package func answered(by read: ReadAsked, among keys: [Key]) -> [Key] {
        order.answered(by: read, among: keys)
    }

    package func shown(listed: Set<Key>, over shown: Set<Key>?, asked read: ReadAsked) -> Set<Key> {
        order.shown(listed: listed, over: shown, asked: read)
    }
}
