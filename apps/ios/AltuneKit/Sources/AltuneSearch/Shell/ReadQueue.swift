import Observation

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
    package func run<Result: SkippedRead>(_ read: () async -> Result) async -> Result {
        guard await turn() else { return .skipped }
        defer { pass() }
        return await read()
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
