import AltuneShared
import Foundation

extension WallClock {
    func pause(seconds: TimeInterval) async -> Bool {
        let deadline = now().addingTimeInterval(seconds)
        guard (try? await sleep(until: deadline)) != nil else { return false }
        return !Task.isCancelled
    }
}
