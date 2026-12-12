import AltuneShared
import Foundation

public final class ManualWallClock: WallClock, MonotonicClock, @unchecked Sendable {
    private struct Sleeper {
        let deadline: Date
        let continuation: CheckedContinuation<Void, any Error>
    }

    private let waitList = WaitList()
    private let lock = NSLock()
    private let origin: Date
    private var current: Date
    private var sleepers: [UUID: Sleeper] = [:]
    private var cancelledBeforeSleeping: Set<UUID> = []

    public init(start: Date) {
        origin = start
        current = start
    }

    public func now() -> Date {
        lock.withLock { current }
    }

    public func nowMs() -> Int {
        lock.withLock { Int((current.timeIntervalSince(origin) * 1_000).rounded()) }
    }

    public var pendingDeadlines: [Date] {
        lock.withLock { sleepers.values.map(\.deadline).sorted() }
    }

    public func advance(by seconds: TimeInterval) {
        let due: [Sleeper] = lock.withLock {
            current = current.addingTimeInterval(seconds)
            let dueIDs = sleepers.filter { $0.value.deadline <= current }.map(\.key)
            return dueIDs.compactMap { sleepers.removeValue(forKey: $0) }
        }
        for sleeper in due {
            sleeper.continuation.resume()
        }
    }

    public func waitForSleepers(_ count: Int) async throws {
        let id = UUID()
        let watchdog = waitList.watchdog(
            id, what: "\(count) sleeper(s) on the clock", timeout: WaitList.defaultTimeout)
        defer { watchdog.cancel() }
        try await withTaskCancellationHandler {
            try await withCheckedThrowingContinuation { continuation in
                let ready = lock.withLock {
                    guard sleepers.count < count else { return true }
                    waitList.add(id, threshold: count, continuation)
                    return false
                }
                if ready { continuation.resume() }
            }
        } onCancel: {
            waitList.fail(id, with: CancellationError())
        }
    }

    public func sleep(until deadline: Date) async throws {
        let id = UUID()
        try await withTaskCancellationHandler {
            try await withCheckedThrowingContinuation { continuation in
                register(id, deadline: deadline, continuation: continuation)
            }
        } onCancel: {
            cancel(id)
        }
    }

    private func register(
        _ id: UUID,
        deadline: Date,
        continuation: CheckedContinuation<Void, any Error>
    ) {
        enum Outcome {
            case resume
            case cancel
            case wait(sleeperCount: Int)
        }
        let outcome: Outcome = lock.withLock {
            if cancelledBeforeSleeping.remove(id) != nil { return .cancel }
            if deadline <= current { return .resume }
            sleepers[id] = Sleeper(deadline: deadline, continuation: continuation)
            return .wait(sleeperCount: sleepers.count)
        }
        switch outcome {
        case .resume:
            continuation.resume()
        case .cancel:
            continuation.resume(throwing: CancellationError())
        case .wait(let sleeperCount):
            waitList.release(upTo: sleeperCount)
        }
    }

    private func cancel(_ id: UUID) {
        let sleeper: Sleeper? = lock.withLock {
            guard let sleeper = sleepers.removeValue(forKey: id) else {
                cancelledBeforeSleeping.insert(id)
                return nil
            }
            return sleeper
        }
        sleeper?.continuation.resume(throwing: CancellationError())
    }
}
