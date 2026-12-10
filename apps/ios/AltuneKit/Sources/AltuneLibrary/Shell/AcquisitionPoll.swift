import AltuneShared
import Foundation

/// Looks at a list again every five seconds while any of its tracks is still downloading.
/// It sleeps only through the `WallClock`, so a test drives it with a manual clock.
@MainActor
final class AcquisitionPoll {
    static let interval: TimeInterval = 5

    private let clock: any WallClock
    private var task: Task<Void, Never>?

    init(clock: any WallClock) {
        self.clock = clock
    }

    func start(
        while isAcquiring: @escaping @MainActor @Sendable () -> Bool,
        refresh: @escaping @MainActor @Sendable () async -> Void
    ) {
        guard !Task.isCancelled, task == nil, isAcquiring() else { return }
        task = Task { [weak self, clock] in
            while !Task.isCancelled, isAcquiring() {
                let deadline = clock.now().addingTimeInterval(Self.interval)
                guard (try? await clock.sleep(until: deadline)) != nil else { return }
                await refresh()
            }
            if !Task.isCancelled { self?.task = nil }
        }
    }

    func stop() {
        task?.cancel()
        task = nil
    }

    func finished() async {
        await task?.value
    }
}
