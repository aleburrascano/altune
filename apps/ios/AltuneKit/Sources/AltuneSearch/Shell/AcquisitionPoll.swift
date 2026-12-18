import AltuneShared
import Foundation

@MainActor
final class AcquisitionPoll {
    static let intervalSeconds: TimeInterval = 5
    static let budgetSeconds: TimeInterval = 180
    static let maximumLooks = Int(budgetSeconds / intervalSeconds)

    private let clock: any WallClock
    private var task: Task<Void, Never>?

    init(clock: any WallClock) {
        self.clock = clock
    }

    func start(
        while isAcquiring: @escaping @MainActor @Sendable () -> Bool,
        refresh: @escaping @MainActor @Sendable () async -> Void
    ) {
        guard task == nil, isAcquiring() else { return }
        task = Task { [weak self, clock] in
            var looks = 0
            while !Task.isCancelled, isAcquiring(), looks < Self.maximumLooks {
                guard await clock.pause(seconds: Self.intervalSeconds) else { return }
                await refresh()
                looks += 1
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
