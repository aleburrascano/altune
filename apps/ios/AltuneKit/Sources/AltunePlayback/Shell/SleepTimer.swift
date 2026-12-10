/// Pauses playback after a chosen number of minutes. It wakes only when the minutes left change
/// (and at the end), reading the monotonic clock, so a wall-clock change cannot cut it short.
@MainActor
final class SleepTimer {
    var onChange: @MainActor () -> Void = {}
    var onElapsed: @MainActor () -> Void = {}

    private let clock: any MonotonicClock
    private let timers: any Timers
    private var endsAtMs: Int?
    private var stopWaiting: (@MainActor () -> Void)?

    init(clock: any MonotonicClock, timers: any Timers) {
        self.clock = clock
        self.timers = timers
    }

    var minutesLeft: Int? {
        endsAtMs.map { SleepRules.minutesLeft(remainingMs: $0 - clock.nowMs()) }
    }

    func start(minutes: Int) {
        clearWait()
        endsAtMs = SleepRules.endsAtMs(nowMs: clock.nowMs(), minutes: minutes)
        check()
    }

    func cancel() {
        clearWait()
        guard endsAtMs != nil else { return }
        endsAtMs = nil
        onChange()
    }

    private func clearWait() {
        stopWaiting?()
        stopWaiting = nil
    }

    private func check() {
        stopWaiting = nil
        guard let endsAtMs else { return }
        let remaining = endsAtMs - clock.nowMs()
        if SleepRules.hasElapsed(remainingMs: remaining) {
            self.endsAtMs = nil
            onElapsed()
            onChange()
            return
        }
        onChange()
        let wait = SleepRules.nextCheckMs(remainingMs: remaining)
        stopWaiting = timers.after(milliseconds: wait) { [weak self] in
            self?.check()
        }
    }
}
