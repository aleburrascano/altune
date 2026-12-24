import AltuneShared
import Foundation

@MainActor
final class Poll {
    private let clock: any WallClock
    private let budget: PollBudget
    private var task: Task<Void, Never>?

    init(clock: any WallClock, budget: PollBudget) {
        self.clock = clock
        self.budget = budget
    }

    func start(
        while isWanted: @escaping @MainActor @Sendable () -> Bool,
        refresh: @escaping @MainActor @Sendable () async -> Void
    ) {
        guard PollBudget.starts(isPolling: task != nil, isWanted: isWanted()) else { return }
        task = Task { [weak self, clock, budget] in
            var looks = 0
            let goesOn = { @MainActor (looks: Int) in
                budget.continues(isCancelled: Task.isCancelled, isWanted: isWanted(), looks: looks)
            }
            while goesOn(looks) {
                guard await clock.pause(seconds: budget.intervalSeconds) else { return }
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
