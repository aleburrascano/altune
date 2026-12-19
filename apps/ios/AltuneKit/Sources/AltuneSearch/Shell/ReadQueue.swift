import Observation

@MainActor
@Observable
package final class ReadQueue {
    package private(set) var waiting = 0

    @ObservationIgnored private var isReading = false
    @ObservationIgnored private var turns: [CheckedContinuation<Void, Never>] = []

    package nonisolated init() {}

    package func run<Result>(_ read: () async -> Result) async -> Result {
        if isReading {
            waiting += 1
            await withCheckedContinuation { turns.append($0) }
            waiting -= 1
        }
        isReading = true
        let result = await read()
        if turns.isEmpty {
            isReading = false
        } else {
            turns.removeFirst().resume()
        }
        return result
    }
}
