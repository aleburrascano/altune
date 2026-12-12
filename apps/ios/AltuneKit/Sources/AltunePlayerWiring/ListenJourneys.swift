import AltunePlayback
import AltuneShared
import AltuneTelemetry

public struct ListenJourneyDeps {
    let journeys: JourneyEnv
    let record: (ClientEvent) -> Void
    let isOnline: () -> Bool
    let clock: any MonotonicClock

    public init(
        journeys: JourneyEnv,
        record: @escaping (ClientEvent) -> Void,
        isOnline: @escaping () -> Bool,
        clock: any MonotonicClock
    ) {
        self.journeys = journeys
        self.record = record
        self.isOnline = isOnline
        self.clock = clock
    }
}

@MainActor
public final class ListenJourneys {
    private let deps: ListenJourneyDeps
    private var key: String?
    private var phase = PlayerPhase.idle
    private var requested: Journey<PlayRequestedStart>?
    private var afterEnd: Journey<TrackEndedStart>?
    private var listening: Journey<AudioAudibleStart>?
    private var stalledAtMs: Int?
    private var stallMs = 0

    public init(_ deps: ListenJourneyDeps) {
        self.deps = deps
    }

    public static func queueRestored(
        _ restored: QueueRestoreReport, opened: Journey<AppOpenedStart>
    ) -> ClientEvent? {
        ClientEvent.endQueueRestored(
            journey: opened, sameTrack: restored.sameTrack, positionMs: restored.positionMs,
            fetchSavedQueueMs: restored.fetchSavedQueueMs, loadTracksMs: restored.loadTracksMs)
    }

    public static func recordQueueRestored(
        _ restored: QueueRestoreReport,
        opened: Journey<AppOpenedStart>,
        owner: String,
        on recorder: TelemetryRecorder
    ) {
        recorder.setOwner(owner)
        recorder.record(queueRestored(restored, opened: opened))
    }

    public func observe(_ snapshot: PlayerSnapshot) {
        let previous = phase
        phase = snapshot.phase
        let nextKey = snapshot.current?.key
        let restarted = snapshot.phase == .loading && [.ended, .failed, .idle].contains(previous)
        if nextKey != key || restarted {
            leave(completed: false, noError: true)
            requested = nil
            key = nextKey
            if nextKey != nil, snapshot.phase == .loading { request() }
        }
        switch snapshot.phase {
        case .playing: audible()
        case .loading: stallIfListening(after: previous)
        case .ended: trackEnded()
        case .failed: failed()
        case .idle: stopped()
        case .paused: break
        }
    }

    private func request() {
        if afterEnd != nil { return }
        let started = ClientEvent.beginPlayRequested(
            env: deps.journeys, savedOffline: false, online: deps.isOnline())
        requested = started.journey
        deps.record(started.event)
    }

    private func audible() {
        resumeFromStall()
        let started: StartedJourney<AudioAudibleStart>?
        if let requested {
            started = continueAudible(requested)
            self.requested = nil
        } else if let afterEnd {
            started = continueAudible(afterEnd)
            self.afterEnd = nil
        } else {
            return
        }
        guard let started else { return }
        listening = started.journey
        deps.record(started.event)
    }

    private func continueAudible<Start: AudioAudibleStarts>(
        _ journey: Journey<Start>
    ) -> StartedJourney<AudioAudibleStart>? {
        ClientEvent.continueAudioAudible(
            journey: journey, env: deps.journeys, nextWasPrefetched: false, savedOffline: false,
            online: deps.isOnline())
    }

    private func stallIfListening(after previous: PlayerPhase) {
        guard listening != nil, previous == .playing else { return }
        stalledAtMs = deps.clock.nowMs()
    }

    private func resumeFromStall() {
        guard let since = stalledAtMs else { return }
        stallMs += max(0, deps.clock.nowMs() - since)
        stalledAtMs = nil
    }

    private func trackEnded() {
        guard listening != nil else { return }
        leave(completed: true, noError: true)
        let started = ClientEvent.beginTrackEnded(env: deps.journeys)
        afterEnd = started.journey
        deps.record(started.event)
    }

    private func failed() {
        leave(completed: false, noError: false)
        requested = nil
        afterEnd = nil
    }

    private func stopped() {
        leave(completed: false, noError: true)
        requested = nil
        afterEnd = nil
        key = nil
    }

    private func leave(completed: Bool, noError: Bool) {
        guard let journey = listening else { return }
        listening = nil
        resumeFromStall()
        let stalled = stallMs
        stallMs = 0
        let cause: EventTrackLeftStallCause? = stalled > 0 ? .network : nil
        let ended = ClientEvent.endTrackLeft(
            journey: journey, noError: noError, stallMs: stalled, stallCause: cause,
            completed: completed)
        guard let event = ended else { return }
        deps.record(event)
    }
}
