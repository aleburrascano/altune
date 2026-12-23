import AltuneShared
import Foundation

@MainActor
final class Debounce {
    private let clock: any WallClock
    private let seconds: TimeInterval
    private var task: Task<Void, Never>?

    init(clock: any WallClock, seconds: TimeInterval) {
        self.clock = clock
        self.seconds = seconds
    }

    func run(_ work: @escaping @MainActor () async -> Void) {
        task?.cancel()
        task = Task { [clock, seconds] in
            guard await clock.pause(seconds: seconds) else { return }
            await work()
        }
    }

    func cancel() {
        task?.cancel()
    }

    func settled() async {
        await task?.finished()
    }
}
