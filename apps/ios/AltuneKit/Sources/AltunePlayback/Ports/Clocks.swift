/// Milliseconds on a clock that only moves forward and ignores the wall clock being set. Every
/// duration the player measures (play-start timing, the sleep timer, recovery cooldowns) reads
/// this one, never `Date`.
public protocol MonotonicClock: Sendable {
    func nowMs() -> Int
}

/// Runs a closure once after a delay, on the main actor. Cancelling a run that already happened
/// does nothing.
public protocol Timers: Sendable {
    @MainActor
    func after(
        milliseconds: Int,
        _ run: @escaping @MainActor () -> Void
    ) -> @MainActor () -> Void
}

/// What the play-start timing asks about the app: when it launched, and whether sign-in is
/// still renewing.
public struct PlayProbes: Sendable {
    public let launchedAtMs: Int
    public let isSessionRenewing: @Sendable @MainActor () -> Bool

    public init(launchedAtMs: Int, isSessionRenewing: @escaping @Sendable @MainActor () -> Bool) {
        self.launchedAtMs = launchedAtMs
        self.isSessionRenewing = isSessionRenewing
    }
}
