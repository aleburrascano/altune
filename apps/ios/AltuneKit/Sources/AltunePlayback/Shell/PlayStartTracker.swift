import AltuneShared

@MainActor
final class PlayStartTracker {
    private enum Outcome: String {
        case playing
        case neverStarted = "never_started"
    }

    private struct Pending {
        let trigger: PlayTrigger
        let cold: Bool
        var marks: PlayMarks
        let cancelGiveUp: @MainActor () -> Void
    }

    private struct AwaitingProgress {
        let start: Pending
        let payload: PlayStartPayload
        let playingAtMs: Int
        let cancelDeadline: @MainActor () -> Void
        var baselineMs: Int?
    }

    private let sink: any PlayStartSink
    private let clock: any MonotonicClock
    private let timers: any Timers
    private let probes: PlayProbes
    private var pending: Pending?
    private var awaiting: AwaitingProgress?
    private var hasBeenAudible = false
    private var hasBegun = false

    init(
        sink: any PlayStartSink,
        clock: any MonotonicClock,
        timers: any Timers,
        probes: PlayProbes
    ) {
        self.sink = sink
        self.clock = clock
        self.timers = timers
        self.probes = probes
    }

    func begin(_ trigger: PlayTrigger) {
        finishProgress(progressMs: nil)
        discardPending()
        let requestedAt = clock.nowMs()
        let marks = PlayMarks(
            requestedAtMs: requestedAt,
            firstSinceLaunch: !hasBegun,
            sinceLaunchMs: PlayStartRules.since(probes.launchedAtMs, requestedAt),
            sessionRenewing: probes.isSessionRenewing()
        )
        hasBegun = true
        let cancelGiveUp = timers.after(milliseconds: PlayStartRules.giveUpMs) { [weak self] in
            self?.settle(.neverStarted)
        }
        pending = Pending(
            trigger: trigger, cold: !hasBeenAudible, marks: marks, cancelGiveUp: cancelGiveUp)
    }

    func noteURLsResolved() {
        let now = clock.nowMs()
        mark { $0.urlsAtMs = $0.urlsAtMs ?? now }
    }

    func noteReady() {
        let now = clock.nowMs()
        mark { $0.readyAtMs = $0.readyAtMs ?? now }
    }

    func noteURLPrefetched() {
        mark { $0.urlPrefetched = true }
    }

    private func mark(_ change: (inout PlayMarks) -> Void) {
        guard var start = pending else { return }
        change(&start.marks)
        pending = start
    }

    func notePlaying() {
        settle(.playing)
    }

    func noteProgress(positionMs: Int) {
        guard var waiting = awaiting else { return }
        let baseline = waiting.baselineMs ?? positionMs
        waiting.baselineMs = baseline
        awaiting = waiting
        if positionMs > baseline {
            finishProgress(progressMs: PlayStartRules.since(waiting.playingAtMs, clock.nowMs()))
        }
    }

    func noteNotPlaying() {
        finishProgress(progressMs: nil)
    }

    func cancel() {
        finishProgress(progressMs: nil)
        discardPending()
    }

    func reset() {
        discardPending()
        awaiting?.cancelDeadline()
        awaiting = nil
        hasBeenAudible = false
    }

    private func discardPending() {
        pending?.cancelGiveUp()
        pending = nil
    }

    private func settle(_ outcome: Outcome) {
        guard let start = pending else { return }
        discardPending()
        let nowMs = clock.nowMs()
        let steps = PlayStartRules.payload(start.marks, nowMs: nowMs)
        if outcome == .neverStarted {
            send(start, outcome, steps)
            return
        }
        hasBeenAudible = true
        let window = PlayStartRules.progressWindowMs
        let cancelDeadline = timers.after(milliseconds: window) { [weak self] in
            self?.finishProgress(progressMs: nil)
        }
        awaiting = AwaitingProgress(
            start: start, payload: steps, playingAtMs: nowMs, cancelDeadline: cancelDeadline,
            baselineMs: nil)
    }

    private func finishProgress(progressMs: Int?) {
        guard let waiting = awaiting else { return }
        awaiting = nil
        waiting.cancelDeadline()
        var payload = waiting.payload
        if let progressMs { payload["progress_ms"] = .number(progressMs) }
        send(waiting.start, .playing, payload)
    }

    private func send(_ start: Pending, _ outcome: Outcome, _ steps: PlayStartPayload) {
        var payload = steps
        payload["outcome"] = .text(outcome.rawValue)
        payload["trigger"] = .text(start.trigger.rawValue)
        payload["cold"] = .flag(start.cold)
        let sink = sink
        Task { await sink.record(payload) }
    }
}
