public protocol MonotonicClock: Sendable {
    func nowMs() -> Int
}

public protocol Timers: Sendable {
    @MainActor
    func after(
        milliseconds: Int,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void
}

public struct PlayProbes: Sendable {
    public let launchedAtMs: Int
    public let isSessionRenewing: @Sendable @MainActor () -> Bool

    public init(launchedAtMs: Int, isSessionRenewing: @escaping @Sendable @MainActor () -> Bool) {
        self.launchedAtMs = launchedAtMs
        self.isSessionRenewing = isSessionRenewing
    }
}
