import AltuneShared
import Foundation

public final class ManualWallClock: WallClock, @unchecked Sendable {
    private struct Sleeper {
        let deadline: Date
        let continuation: CheckedContinuation<Void, any Error>
    }

    private struct Watcher {
        let count: Int
        let continuation: CheckedContinuation<Void, Never>
    }

    private let lock = NSLock()
    private var current: Date
    private var sleepers: [UUID: Sleeper] = [:]
    private var cancelledBeforeSleeping: Set<UUID> = []
    private var watchers: [Watcher] = []

    public init(start: Date) {
        current = start
    }

    public func now() -> Date {
        lock.withLock { current }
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

    public func waitForSleepers(_ count: Int) async {
        await withCheckedContinuation { continuation in
            let ready = lock.withLock {
                guard sleepers.count < count else { return true }
                watchers.append(Watcher(count: count, continuation: continuation))
                return false
            }
            if ready { continuation.resume() }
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
            case wait([Watcher])
        }
        let outcome: Outcome = lock.withLock {
            if cancelledBeforeSleeping.remove(id) != nil { return .cancel }
            if deadline <= current { return .resume }
            sleepers[id] = Sleeper(deadline: deadline, continuation: continuation)
            let ready = watchers.filter { $0.count <= sleepers.count }
            watchers.removeAll { $0.count <= sleepers.count }
            return .wait(ready)
        }
        switch outcome {
        case .resume:
            continuation.resume()
        case .cancel:
            continuation.resume(throwing: CancellationError())
        case .wait(let ready):
            for watcher in ready {
                watcher.continuation.resume()
            }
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
