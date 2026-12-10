import AltunePlayback
import Foundation

/// One clock a test moves by hand: it is the monotonic clock and the timers at once, so a timer
/// fires exactly when the time it was set for has been reached. Nothing waits on real time.
public final class ManualTime: MonotonicClock, Timers, @unchecked Sendable {
    private struct Job {
        let id: Int
        let dueMs: Int
        let run: @MainActor () -> Void
    }

    private let lock = NSLock()
    private var current = 0
    private var nextID = 0
    private var jobs: [Job] = []
    private var delays: [Int] = []

    public init(startMs: Int = 0) {
        current = startMs
    }

    public func nowMs() -> Int {
        lock.withLock { current }
    }

    /// How many timers are waiting.
    public var pending: Int {
        lock.withLock { jobs.count }
    }

    /// The delay of every timer ever set, in the order they were set.
    public var requestedDelays: [Int] {
        lock.withLock { delays }
    }

    @MainActor
    public func after(
        milliseconds: Int,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void {
        let id = lock.withLock {
            nextID += 1
            delays.append(milliseconds)
            jobs.append(Job(id: nextID, dueMs: current + milliseconds, run: run))
            return nextID
        }
        return { [weak self] in
            self?.lock.withLock { self?.jobs.removeAll { $0.id == id } }
        }
    }

    /// Moves the time on and runs every timer that falls due, in order, including the ones they
    /// set.
    @MainActor
    public func advance(byMs milliseconds: Int) {
        let target = nowMs() + milliseconds
        while let job = nextDue(by: target) {
            job.run()
        }
        lock.withLock { current = target }
    }

    private func nextDue(by target: Int) -> Job? {
        lock.withLock {
            guard let due = jobs.filter({ $0.dueMs <= target }).min(by: { $0.dueMs < $1.dueMs })
            else { return nil }
            jobs.removeAll { $0.id == due.id }
            current = max(current, due.dueMs)
            return due
        }
    }
}
