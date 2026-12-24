public struct AcquisitionStages: Equatable, Sendable {
    public let queueWaitMs: Int?
    public let searchMs: Int?
    public let selectMs: Int?
    public let downloadMs: Int?
    public let verifyMs: Int?
    public let tagMs: Int?
    public let storeMs: Int?
    public let updateTrackMs: Int?

    public init(
        queueWaitMs: Int? = nil,
        searchMs: Int? = nil,
        selectMs: Int? = nil,
        downloadMs: Int? = nil,
        verifyMs: Int? = nil,
        tagMs: Int? = nil,
        storeMs: Int? = nil,
        updateTrackMs: Int? = nil
    ) {
        self.queueWaitMs = queueWaitMs
        self.searchMs = searchMs
        self.selectMs = selectMs
        self.downloadMs = downloadMs
        self.verifyMs = verifyMs
        self.tagMs = tagMs
        self.storeMs = storeMs
        self.updateTrackMs = updateTrackMs
    }
}

public enum EndReport: Equatable, Sendable {
    case ready(AcquisitionStages)
    case failed(ErrorReason, AcquisitionStages)
}

package enum StatusReport: Equatable, Sendable {
    case ended(EndReport)
    case pending
    case missing
    case unknown

    package var news: TrackNews? {
        switch self {
        case .ended(.ready): .completed
        case .ended(.failed(let reason, _)): .failed(reason)
        case .missing: .deleted
        case .pending, .unknown: nil
        }
    }

    package func end(announced: EndReport) -> EndReport? {
        switch self {
        case .ended(let end): end
        case .pending: nil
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
