import AltuneShared
import Foundation

@MainActor
final class AcquisitionPoll {
    static let intervalSeconds = AcquisitionBudget.intervalSeconds

    private let clock: any WallClock
    private var task: Task<Void, Never>?

    init(clock: any WallClock) {
        self.clock = clock
    }

    func start(
        while isAcquiring: @escaping @MainActor @Sendable () -> Bool,
        refresh: @escaping @MainActor @Sendable () async -> Void
    ) {
        guard AcquisitionBudget.starts(isPolling: task != nil, isAcquiring: isAcquiring()) else {
            return
        }
        task = Task { [weak self, clock] in
            var looks = 0
            let goesOn = { @MainActor (looks: Int) in
                AcquisitionBudget.continues(
                    isCancelled: Task.isCancelled, isAcquiring: isAcquiring(), looks: looks)
            }
            while goesOn(looks) {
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
        await task?.finished()
    }
}
