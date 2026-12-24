import AltuneAuthTesting
import Foundation

public actor CallLog<Call: Sendable & Equatable> {
    public static var timeout: Duration { .seconds(5) }

    private struct Waiter {
        let count: Int
        let matching: @Sendable (Call) -> Bool
        let continuation: CheckedContinuation<Void, any Error>
    }

    public private(set) var calls: [Call] = []
    private var waiters: [UUID: Waiter] = [:]

    public init() {}

    public func record(_ call: Call) {
        calls.append(call)
        let ready = waiters.filter { satisfied($0.value) }
        for (id, waiter) in ready {
            waiters[id] = nil
            waiter.continuation.resume()
        }
    }

    public func waitForCalls(
        _ count: Int,
        matching: @escaping @Sendable (Call) -> Bool = { _ in true }
    ) async throws {
        let waiter = { (continuation: CheckedContinuation<Void, any Error>) in
            Waiter(count: count, matching: matching, continuation: continuation)
        }
        let id = UUID()
        let watchdog = Task { [weak self] in
            guard (try? await Task.sleep(for: Self.timeout)) != nil else { return }
            await self?.expire(id, waitingFor: count)
        }
        defer { watchdog.cancel() }
        try await withCheckedThrowingContinuation { continuation in
            let pending = waiter(continuation)
            if satisfied(pending) {
                continuation.resume()
            } else {
                waiters[id] = pending
            }
        }
    }

    public func count(matching: @Sendable (Call) -> Bool) -> Int {
        calls.filter(matching).count
    }

    private func satisfied(_ waiter: Waiter) -> Bool {
        calls.filter(waiter.matching).count >= waiter.count
    }

    private func expire(_ id: UUID, waitingFor count: Int) {
        guard let waiter = waiters.removeValue(forKey: id) else { return }
        waiter.continuation.resume(
            throwing: WaitTimedOut(what: "\(count) call(s) to the fake", timeout: Self.timeout)
        )
    }
}

public actor Gate {
    private var isOpen = false
    private var waiting: [UUID: CheckedContinuation<Void, Never>] = [:]

    public init() {}

    public func pass() async {
        guard !isOpen else { return }
        let id = UUID()
        await withTaskCancellationHandler {
            await withCheckedContinuation { continuation in
                if Task.isCancelled {
                    continuation.resume()
                } else {
                    waiting[id] = continuation
                }
            }
        } onCancel: {
            Task { await self.letGo(id) }
        }
    }

    public func passEvenIfCancelled() async {
        guard !isOpen else { return }
        await withCheckedContinuation { waiting[UUID()] = $0 }
    }

    public func open() {
        isOpen = true
        let held = waiting.values
        waiting = [:]
        for continuation in held {
            continuation.resume()
        }
    }

    private func letGo(_ id: UUID) {
        waiting.removeValue(forKey: id)?.resume()
    }
}
