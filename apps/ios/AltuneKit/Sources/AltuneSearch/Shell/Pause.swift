import AltuneShared
import Foundation

extension WallClock {
    func pause(seconds: TimeInterval) async -> Bool {
        let deadline = now().addingTimeInterval(seconds)
        do {
            try await sleep(until: deadline)
        } catch {
            return false
        }
        return !Task.isCancelled
    }
}
