public enum ListenSignalType: String, CaseIterable, Sendable {
    case play
    case skip
    case completed

    public var eventType: EventType {
        switch self {
        case .play:
            return .play
        case .skip:
            return .skip
        case .completed:
            return .completed
        }
    }
}

public enum ListenPhase: Equatable, Sendable {
    case idle
    case loading
    case playing
    case paused
    case ended
    case failed
}

/// The track a listen is counted for: the key tells two tracks apart, the length is the fallback
/// when the player does not know it yet.
public struct ListenTrack: Equatable, Sendable {
    public let key: String
    public let durationSeconds: Int?

    public init(key: String, durationSeconds: Int? = nil) {
        self.key = key
        self.durationSeconds = durationSeconds
    }
}

public struct ListenSnapshot: Equatable, Sendable {
    public let track: ListenTrack?
    public let phase: ListenPhase
    public let positionMs: Int
    public let durationMs: Int

    public init(track: ListenTrack?, phase: ListenPhase, positionMs: Int, durationMs: Int) {
        self.track = track
        self.phase = phase
        self.positionMs = positionMs
        self.durationMs = durationMs
    }
}

public struct ListenSignal: Equatable, Sendable {
    public let type: ListenSignalType
    public let track: ListenTrack
    public let dwellMs: Int?

    public init(type: ListenSignalType, track: ListenTrack, dwellMs: Int?) {
        self.type = type
        self.track = track
        self.dwellMs = dwellMs
    }
}

public struct ListenState: Equatable, Sendable {
    public let track: ListenTrack?
    let staleMs: Int
    let playSent: Bool
    let endedSent: Bool
    let lastPositionMs: Int
    let lastDurationMs: Int

    public static let idle = ListenState(
        track: nil, staleMs: 0, playSent: false, endedSent: false, lastPositionMs: 0,
        lastDurationMs: 0)
}

public struct ListenStep: Equatable, Sendable {
    public let state: ListenState
    public let signals: [ListenSignal]
}

/// The pure state machine that turns what the player reports into `play`, `skip` and `completed`.
/// Feed it each snapshot with the state it returned last. Held to
/// `packages/test-cases/telemetry/listen-signals.json`.
public enum ListenSignals {
    public static let thresholdMilliseconds = 30_000
    public static let thresholdFraction = 0.5
    public static let completionEpsilonMilliseconds = 2000

    /// How long a track must play to count: half of a short track, else 30 seconds.
    public static func thresholdMs(duration durationMs: Int) -> Double {
        guard durationMs > 0 else { return Double(thresholdMilliseconds) }
        return min(Double(thresholdMilliseconds), Double(durationMs) * thresholdFraction)
    }

    public static func next(_ state: ListenState, _ snapshot: ListenSnapshot) -> ListenStep {
        guard let track = snapshot.track else { return ListenStep(state: .idle, signals: []) }
        if state.track?.key != track.key {
            return ListenStep(state: opened(track, snapshot), signals: leftBehind(state))
        }
        if snapshot.phase == .ended { return ended(state, snapshot, track) }
        return playing(state, snapshot, track)
    }

    private static func duration(of snapshot: ListenSnapshot, _ track: ListenTrack) -> Int {
        if snapshot.durationMs > 0 { return snapshot.durationMs }
        return (track.durationSeconds ?? 0) * 1000
    }

    private static func leftBehind(_ state: ListenState) -> [ListenSignal] {
        guard let track = state.track, !state.endedSent, state.lastPositionMs > 0 else { return [] }
        let finished =
            state.lastDurationMs > 0
            && state.lastPositionMs >= state.lastDurationMs - completionEpsilonMilliseconds
        return [
            ListenSignal(
                type: finished ? .completed : .skip, track: track, dwellMs: state.lastPositionMs)
        ]
    }

    private static func opened(_ track: ListenTrack, _ snapshot: ListenSnapshot) -> ListenState {
        ListenState(
            track: track, staleMs: snapshot.positionMs, playSent: false, endedSent: false,
            lastPositionMs: 0, lastDurationMs: 0)
    }

    private static func ended(
        _ state: ListenState, _ snapshot: ListenSnapshot, _ track: ListenTrack
    ) -> ListenStep {
        if state.endedSent { return ListenStep(state: state, signals: []) }
        let dwell = max(state.lastPositionMs, snapshot.positionMs)
        let next = ListenState(
            track: state.track, staleMs: state.staleMs, playSent: state.playSent, endedSent: true,
            lastPositionMs: state.lastPositionMs, lastDurationMs: state.lastDurationMs)
        let signal = ListenSignal(type: .completed, track: track, dwellMs: dwell > 0 ? dwell : nil)
        return ListenStep(state: next, signals: [signal])
    }

    private static func playing(
        _ state: ListenState, _ snapshot: ListenSnapshot, _ track: ListenTrack
    ) -> ListenStep {
        let current = state.endedSent ? opened(track, snapshot) : state
        let length = duration(of: snapshot, track)
        let crossed =
            !current.playSent && snapshot.positionMs != current.staleMs
            && Double(snapshot.positionMs) >= thresholdMs(duration: length)
        let next = ListenState(
            track: current.track, staleMs: current.staleMs,
            playSent: current.playSent || crossed, endedSent: current.endedSent,
            lastPositionMs: snapshot.positionMs, lastDurationMs: length)
        return ListenStep(
            state: next,
            signals: crossed ? [ListenSignal(type: .play, track: track, dwellMs: nil)] : [])
    }
}
