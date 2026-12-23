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
    public let refusal: RetryRefusal?

    public init(
        trackID: String,
        phase: Phase,
        title: String?,
        artist: String?,
        refusal: RetryRefusal? = nil
    ) {
        self.trackID = trackID
        self.phase = phase
        self.title = title
        self.artist = artist
        self.refusal = refusal
    }

    public var offersRetry: Bool {
        phase.isFailed && refusal?.isSongGone != true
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
    case retrySent(trackID: String)
    case retried(trackID: String)
    case retryRefused(trackID: String, refusal: RetryRefusal)
    case dismissed(trackID: String)
    case failedCleared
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

public struct LifecycleState: Sendable, Equatable {
    public static let empty = LifecycleState()
    public static let statusLimit = 256
    public static let failedLimit = 256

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

    public var items: [DownloadEntry] {
        entryOrder.compactMap { entries[$0] }
    }

    public static func == (left: Self, right: Self) -> Bool {
        left.entries == right.entries && left.statuses == right.statuses
    }

    public var canClearFailed: Bool { failedIDs.count > 1 }

    fileprivate var failedIDs: [String] {
        entryOrder.filter { entries[$0]?.phase == .failed }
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

public enum Lifecycle {
    public static let finishingDwellMilliseconds = 500
    public static let doneHoldMilliseconds = 1_200

    public static func next(_ state: LifecycleState, _ event: LifecycleEvent) -> LifecycleStep? {
        switch event {
        case .started(let trackID, let meta):
            return started(state, trackID, meta)
        case .progressed(let trackID, let phase, let meta):
            return progressed(state, trackID, phase, meta)
        case .completed(let trackID):
            return settledOnce(state, trackID, .finishing, .ready)
        case .failed(let trackID):
            return settledOnce(state, trackID, .failed, .failed)
        case .replaceFailed(let trackID):
            return listedAsFailed(state, trackID, status: .ready)
        case .deleted(let trackID):
            return deleted(state, trackID)
        case .retrySent, .retried, .retryRefused:
            return retry(state, event)
        case .dismissed, .failedCleared:
            return dismissal(state, event)
        case .timer(let trackID, let kind):
            return timer(state, trackID, kind)
        case .signedOut:
            return LifecycleStep(state: .empty, commands: [.clearAll])
        }
    }

    private static func retry(_ state: LifecycleState, _ event: LifecycleEvent) -> LifecycleStep? {
        switch event {
        case .retrySent(let trackID): retrySent(state, trackID)
        case .retried(let trackID): retried(state, trackID)
        case .retryRefused(let trackID, let refusal): refused(state, trackID, refusal)
        default: nil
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

    private static func retrySent(_ state: LifecycleState, _ trackID: String) -> LifecycleStep? {
        guard state.entries[trackID]?.phase == .failed else { return nil }
        let next = upsert(state, trackID, .retrying, .none, status: nil)
        return LifecycleStep(state: next, commands: [.clear(trackID: trackID)])
    }

    private static func retried(_ state: LifecycleState, _ trackID: String) -> LifecycleStep? {
        guard state.entries[trackID]?.phase == .retrying else { return nil }
        let next = upsert(state, trackID, .finding, .none, status: .pending)
        return LifecycleStep(state: next, commands: [.clear(trackID: trackID)])
    }

    private static func refused(
        _ state: LifecycleState, _ trackID: String, _ refusal: RetryRefusal
    ) -> LifecycleStep? {
        guard state.entries[trackID]?.phase == .retrying else { return nil }
        return listedAsFailed(state, trackID, status: nil, refusal: refusal)
    }

    private static func started(
        _ state: LifecycleState, _ trackID: String, _ meta: Meta
    ) -> LifecycleStep? {
        let entry = state.entries[trackID]
        let isStale = state.statuses[trackID] == .ready || isBehind(entry, .finding)
        if isStale && entry?.phase.isFailed != true { return nil }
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
            return entry.phase == .done ? removed(state, [trackID]) : nil
        }
    }

    private static func settledOnce(
        _ state: LifecycleState, _ trackID: String, _ phase: Phase, _ status: TrackStatus
    ) -> LifecycleStep? {
        let shown = state.entries[trackID]?.phase
        let isOver = shown == nil || shown == .done
        if isOver && state.statuses[trackID] == status { return nil }
        if phase == .failed { return listedAsFailed(state, trackID, status: status) }
        let next = upsert(state, trackID, phase, .none, status: status)
        let dwell = TimerCommand.start(
            trackID: trackID, timer: .dwell, milliseconds: finishingDwellMilliseconds)
        return LifecycleStep(state: next, commands: [.clear(trackID: trackID), dwell])
    }

    private static func listedAsFailed(
        _ state: LifecycleState,
        _ trackID: String,
        status: TrackStatus?,
        refusal: RetryRefusal? = nil
    ) -> LifecycleStep {
        let next = upsert(state, trackID, .failed, .none, status: status, refusal: refusal)
        let others = next.failedIDs.filter { $0 != trackID }
        let surplus = max(others.count + 1 - LifecycleState.failedLimit, 0)
        let kept = removed(next, Array(others.prefix(surplus)))
        return LifecycleStep(
            state: kept.state, commands: [.clear(trackID: trackID)] + kept.commands)
    }

    private static func dismissal(
        _ state: LifecycleState, _ event: LifecycleEvent
    ) -> LifecycleStep? {
        var trackIDs = state.failedIDs
        if case .dismissed(let trackID) = event {
            trackIDs = state.entries[trackID]?.phase.isFailed == true ? [trackID] : []
        }
        return trackIDs.isEmpty ? nil : removed(state, trackIDs)
    }

    private static func removed(_ state: LifecycleState, _ trackIDs: [String]) -> LifecycleStep {
        var next = state
        for trackID in trackIDs { next.setEntry(nil, for: trackID) }
        return LifecycleStep(state: next, commands: trackIDs.map { .clear(trackID: $0) })
    }

    private static func isBehind(_ entry: DownloadEntry?, _ next: Phase) -> Bool {
        guard let entry, entry.phase != .retrying else { return false }
        return entry.phase.isSettled || next.rank < entry.phase.rank
    }

    private static func upsert(
        _ state: LifecycleState,
        _ trackID: String,
        _ phase: Phase,
        _ meta: Meta,
        status: TrackStatus?,
        refusal: RetryRefusal? = nil
    ) -> LifecycleState {
        let prior = state.entries[trackID]
        var next = state
        next.setEntry(
            DownloadEntry(
                trackID: trackID,
                phase: phase,
                title: meta.title ?? prior?.title,
                artist: meta.artist ?? prior?.artist,
                refusal: refusal
            ),
            for: trackID
        )
        if let status { next.setStatus(status, for: trackID) }
        return next
    }
}
