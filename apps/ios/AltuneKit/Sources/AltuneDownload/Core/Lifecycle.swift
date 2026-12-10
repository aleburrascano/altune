/// What the server last said about a track's audio.
public enum TrackStatus: String, Equatable, Sendable {
    case pending
    case ready
    case failed
}

public struct Meta: Equatable, Sendable {
    public let title: String?
    public let artist: String?

    public init(title: String?, artist: String?) {
        self.title = title
        self.artist = artist
    }

    public static let none = Meta(title: nil, artist: nil)
}

public struct DownloadEntry: Equatable, Sendable {
    public let trackID: String
    public let phase: Phase
    public let title: String?
    public let artist: String?

    public init(trackID: String, phase: Phase, title: String?, artist: String?) {
        self.trackID = trackID
        self.phase = phase
        self.title = title
        self.artist = artist
    }
}

public enum TimerKind: Equatable, Sendable {
    case dwell
    case hold
}

public enum LifecycleEvent: Equatable, Sendable {
    case started(trackID: String, meta: Meta)
    case progressed(trackID: String, phase: Phase, meta: Meta)
    case completed(trackID: String)
    case failed(trackID: String)
    case replaceFailed(trackID: String)
    case deleted(trackID: String)
    case retried(trackID: String)
    case retryRefused(trackID: String)
    case timer(trackID: String, kind: TimerKind)
    case signedOut
}

public enum TimerCommand: Equatable, Sendable {
    case start(trackID: String, timer: TimerKind, milliseconds: Int)
    case clear(trackID: String)
    case clearAll
}

public struct LifecycleStep: Equatable, Sendable {
    public let state: LifecycleState
    public let commands: [TimerCommand]
}

/// The tracks on the live bar and the last status of each track. `statuses` remembers at most
/// `statusLimit` tracks, the newest.
public struct LifecycleState: Sendable, Equatable {
    public static let empty = LifecycleState()
    public static let statusLimit = 256

    public private(set) var entries: [String: DownloadEntry]
    public private(set) var statuses: [String: TrackStatus]
    private var statusOrder: [String]
    private var entryOrder: [String]

    public init(
        entries: [String: DownloadEntry] = [:],
        statuses: [String: TrackStatus] = [:]
    ) {
        self.entries = entries
        self.statuses = statuses
        self.statusOrder = statuses.keys.sorted()
        self.entryOrder = entries.keys.sorted()
    }

    /// The entries in the order they first appeared, which is the order the list shows.
    public var items: [DownloadEntry] {
        entryOrder.compactMap { entries[$0] }
    }

    /// Two states are equal when they show the same entries and statuses; the order in which
    /// statuses are forgotten is not part of what they say.
    public static func == (left: Self, right: Self) -> Bool {
        left.entries == right.entries && left.statuses == right.statuses
    }

    public var hasRunning: Bool {
        entries.values.contains { !$0.phase.isSettled }
    }

    fileprivate mutating func setEntry(_ entry: DownloadEntry?, for trackID: String) {
        if entry == nil {
            entryOrder.removeAll { $0 == trackID }
        } else if entries[trackID] == nil {
            entryOrder.append(trackID)
        }
        entries[trackID] = entry
    }

    fileprivate mutating func setStatus(_ status: TrackStatus?, for trackID: String) {
        statusOrder.removeAll { $0 == trackID }
        guard let status else {
            statuses[trackID] = nil
            return
        }
        statuses[trackID] = status
        statusOrder.append(trackID)
        while statusOrder.count > Self.statusLimit {
            statuses[statusOrder.removeFirst()] = nil
        }
    }
}

/// The one table that decides which events are stale, how a finished entry lingers and what
/// sign-out clears. Web's `core/lifecycle.ts` is the same table; the shared cases in
/// `packages/test-cases/download/lifecycle.json` hold both to it.
public enum Lifecycle {
    public static let finishingDwellMilliseconds = 500
    public static let doneHoldMilliseconds = 1_200
    public static let failedHoldMilliseconds = 4_000

    /// The next state and the timer commands for an event, or nil when the event is stale and
    /// changes nothing.
    public static func next(_ state: LifecycleState, _ event: LifecycleEvent) -> LifecycleStep? {
        switch event {
        case .started(let trackID, let meta):
            return started(state, trackID, meta)
        case .progressed(let trackID, let phase, let meta):
            return progressed(state, trackID, phase, meta)
        case .completed(let trackID):
            return settled(state, trackID, .finishing, .ready)
        case .failed(let trackID):
            return settled(state, trackID, .failed, .failed)
        case .replaceFailed(let trackID):
            return settled(state, trackID, .failed, .ready)
        case .deleted(let trackID):
            return deleted(state, trackID)
        case .retried(let trackID):
            let next = upsert(state, trackID, .finding, .none, status: .pending)
            return LifecycleStep(state: next, commands: [.clear(trackID: trackID)])
        case .retryRefused(let trackID):
            return refused(state, trackID)
        case .timer(let trackID, let kind):
            return timer(state, trackID, kind)
        case .signedOut:
            return LifecycleStep(state: .empty, commands: [.clearAll])
        }
    }

    private static func progressed(
        _ state: LifecycleState, _ trackID: String, _ phase: Phase, _ meta: Meta
    ) -> LifecycleStep? {
        guard !isBehind(state.entries[trackID], phase) else { return nil }
        return LifecycleStep(state: upsert(state, trackID, phase, meta, status: nil), commands: [])
    }

    private static func deleted(_ state: LifecycleState, _ trackID: String) -> LifecycleStep {
        var next = state
        next.setEntry(nil, for: trackID)
        next.setStatus(nil, for: trackID)
        return LifecycleStep(state: next, commands: [.clear(trackID: trackID)])
    }

    private static func refused(_ state: LifecycleState, _ trackID: String) -> LifecycleStep? {
        guard state.entries[trackID]?.phase == .failed else { return nil }
        return LifecycleStep(
            state: state, commands: [.clear(trackID: trackID), failedHold(trackID)])
    }

    private static func started(
        _ state: LifecycleState, _ trackID: String, _ meta: Meta
    ) -> LifecycleStep? {
        if state.statuses[trackID] == .ready || isBehind(state.entries[trackID], .finding) {
            return nil
        }
        let next = upsert(state, trackID, .finding, meta, status: .pending)
        return LifecycleStep(state: next, commands: [.clear(trackID: trackID)])
    }

    private static func timer(
        _ state: LifecycleState, _ trackID: String, _ kind: TimerKind
    ) -> LifecycleStep? {
        guard let entry = state.entries[trackID] else { return nil }
        switch kind {
        case .dwell:
            guard entry.phase == .finishing else { return nil }
            let done = upsert(state, trackID, .done, .none, status: nil)
            let hold = TimerCommand.start(
                trackID: trackID, timer: .hold, milliseconds: doneHoldMilliseconds)
            return LifecycleStep(state: done, commands: [hold])
        case .hold:
            if entry.phase == .failed && state.hasRunning {
                return LifecycleStep(state: state, commands: [failedHold(trackID)])
            }
            guard entry.phase.isSettled else { return nil }
            var next = state
            next.setEntry(nil, for: trackID)
            return LifecycleStep(state: next, commands: [.clear(trackID: trackID)])
        }
    }

    private static func settled(
        _ state: LifecycleState, _ trackID: String, _ phase: Phase, _ status: TrackStatus
    ) -> LifecycleStep {
        let next = upsert(state, trackID, phase, .none, status: status)
        let timer =
            phase == .failed
            ? failedHold(trackID)
            : TimerCommand.start(
                trackID: trackID, timer: .dwell, milliseconds: finishingDwellMilliseconds)
        return LifecycleStep(state: next, commands: [.clear(trackID: trackID), timer])
    }

    private static func failedHold(_ trackID: String) -> TimerCommand {
        .start(trackID: trackID, timer: .hold, milliseconds: failedHoldMilliseconds)
    }

    private static func isBehind(_ entry: DownloadEntry?, _ next: Phase) -> Bool {
        guard let entry else { return false }
        return entry.phase.isSettled || next.rank < entry.phase.rank
    }

    private static func upsert(
        _ state: LifecycleState,
        _ trackID: String,
        _ phase: Phase,
        _ meta: Meta,
        status: TrackStatus?
    ) -> LifecycleState {
        let prior = state.entries[trackID]
        var next = state
        next.setEntry(
            DownloadEntry(
                trackID: trackID,
                phase: phase,
                title: meta.title ?? prior?.title,
                artist: meta.artist ?? prior?.artist
            ),
            for: trackID
        )
        if let status { next.setStatus(status, for: trackID) }
        return next
    }
}
