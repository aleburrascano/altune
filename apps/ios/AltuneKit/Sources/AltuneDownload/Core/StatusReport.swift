public struct AcquisitionStages: Equatable, Sendable {
    public let queueWaitMilliseconds: Int?
    public let searchMilliseconds: Int?
    public let selectMilliseconds: Int?
    public let downloadMilliseconds: Int?
    public let verifyMilliseconds: Int?
    public let tagMilliseconds: Int?
    public let storeMilliseconds: Int?
    public let updateTrackMilliseconds: Int?

    package init(
        queueWaitMilliseconds: Int? = nil,
        searchMilliseconds: Int? = nil,
        selectMilliseconds: Int? = nil,
        downloadMilliseconds: Int? = nil,
        verifyMilliseconds: Int? = nil,
        tagMilliseconds: Int? = nil,
        storeMilliseconds: Int? = nil,
        updateTrackMilliseconds: Int? = nil
    ) {
        self.queueWaitMilliseconds = queueWaitMilliseconds
        self.searchMilliseconds = searchMilliseconds
        self.selectMilliseconds = selectMilliseconds
        self.downloadMilliseconds = downloadMilliseconds
        self.verifyMilliseconds = verifyMilliseconds
        self.tagMilliseconds = tagMilliseconds
        self.storeMilliseconds = storeMilliseconds
        self.updateTrackMilliseconds = updateTrackMilliseconds
    }
}

public enum EndReport: Equatable, Sendable {
    case ready(AcquisitionStages)
    case failed(ErrorReason, AcquisitionStages)
}

package enum StatusReport: Equatable, Sendable {
    case ended(EndReport, attempt: Attempt? = nil)
    case pending
    case replacing
    case missing
    case unknown

    package var news: TrackNews? {
        switch self {
        case .ended(.ready, _): .completed
        case .ended(.failed(let reason, _), _): .failed(reason)
        case .missing: .deleted
        case .pending, .replacing, .unknown: nil
        }
    }

    var attempt: Attempt? {
        switch self {
        case .ended(_, let attempt): attempt
        case .pending, .replacing, .missing, .unknown: nil
        }
    }

    package func end(announced: EndReport) -> EndReport? {
        switch self {
        case .ended(let end, _): end
        case .pending, .replacing: nil
        case .missing, .unknown: announced
        }
    }
}

extension TrackNews {
    package var announcedEnd: EndReport? {
        switch self {
        case .completed: .ready(AcquisitionStages())
        case .failed(let reason): .failed(reason, AcquisitionStages())
        case .started, .progressed, .replaceFailed, .deleted: nil
        }
    }

    package var reportedPhase: Phase? {
        switch self {
        case .started: .finding
        case .completed: .finishing
        case .failed: .failed
        case .progressed, .replaceFailed, .deleted: nil
        }
    }
}

extension Phase {
    package func isShown(by shown: Phase?) -> Bool {
        guard let shown else { return false }
        if shown == .failed || self == .failed { return shown == self }
        return shown.rank >= rank
    }
}
