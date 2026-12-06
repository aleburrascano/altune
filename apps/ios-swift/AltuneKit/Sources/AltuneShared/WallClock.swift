import Foundation

public protocol WallClock: Sendable {
    func now() -> Date
    func sleep(until deadline: Date) async throws
}

public struct SystemWallClock: WallClock {
    public init() {}

    public func now() -> Date {
        Date()
    }

    public func sleep(until deadline: Date) async throws {
        let seconds = deadline.timeIntervalSince(now())
        guard seconds > 0 else { return }
        try await Task.sleep(for: .seconds(seconds))
    }
}
