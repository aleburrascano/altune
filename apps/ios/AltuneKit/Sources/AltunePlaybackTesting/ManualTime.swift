import AltunePlayback
import AltuneShared
import Foundation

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

    public var pending: Int {
        lock.withLock { jobs.count }
    }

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
