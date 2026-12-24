import AltuneAuthTesting
import AltuneTestSupport
import Foundation
import Observation

@MainActor
func eventually(
    _ condition: @escaping @MainActor () -> Bool
) async throws {
    let deadline = ContinuousClock.now + CallLog<Int>.timeout
    while !condition() {
        let changed = Changed()
        withObservationTracking {
            _ = condition()
        } onChange: {
            Task { await changed.signal() }
        }
        if condition() { return }
        guard await changed.wait(until: deadline) else {
            throw WaitTimedOut(what: "a model change", timeout: CallLog<Int>.timeout)
        }
    }
}

private actor Changed {
    private var fired = false
    private var waiter: CheckedContinuation<Bool, Never>?

    func signal() {
        fired = true
        waiter?.resume(returning: true)
        waiter = nil
    }

    func wait(until deadline: ContinuousClock.Instant) async -> Bool {
        if fired { return true }
        let watchdog = Task { [weak self] in
            guard (try? await Task.sleep(until: deadline)) != nil else { return }
            await self?.expire()
        }
        defer { watchdog.cancel() }
        return await withCheckedContinuation { waiter = $0 }
    }

    private func expire() {
        waiter?.resume(returning: false)
        waiter = nil
    }
}
