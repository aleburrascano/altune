import AltuneShared
import Foundation

public struct RecoveryWindow: Sendable, Equatable {
    public static let durationMilliseconds = 300_000

    private let openedAtMilliseconds: Int

    public init(openedAt: Date) {
        openedAtMilliseconds = Self.milliseconds(of: openedAt)
    }

    public init(openedBy clock: some WallClock) {
        self.init(openedAt: clock.now())
    }

    public func remainingMilliseconds(by clock: some WallClock) -> Int {
        let elapsed = Self.milliseconds(of: clock.now()) - openedAtMilliseconds
        guard elapsed >= 0 else { return 0 }
        return max(0, Self.durationMilliseconds - elapsed)
    }

    public func isOpen(by clock: some WallClock) -> Bool {
        remainingMilliseconds(by: clock) > 0
    }

    private static func milliseconds(of date: Date) -> Int {
        Int((date.timeIntervalSince1970 * 1000).rounded())
    }
}
