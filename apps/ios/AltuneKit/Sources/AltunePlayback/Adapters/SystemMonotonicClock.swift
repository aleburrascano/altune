/// The real monotonic clock: `ContinuousClock`, which keeps counting while the device sleeps and
/// ignores the wall clock being set.
public struct SystemMonotonicClock: MonotonicClock {
    private let origin = ContinuousClock.now

    public init() {}

    public func nowMs() -> Int {
        let (seconds, attoseconds) = (ContinuousClock.now - origin).components
        return Int(seconds) * 1_000 + Int(attoseconds / 1_000_000_000_000_000)
    }
}
