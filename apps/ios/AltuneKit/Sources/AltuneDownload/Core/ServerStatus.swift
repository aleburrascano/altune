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

public struct ServerStatus: Equatable, Sendable {
    public let trackID: String
    public let status: TrackStatus
    public let failureReason: String?
    public let stages: AcquisitionStages?

    public init(
        trackID: String,
        status: TrackStatus,
        failureReason: String? = nil,
        stages: AcquisitionStages? = nil
    ) {
        self.trackID = trackID
        self.status = status
        self.failureReason = failureReason
        self.stages = stages
    }

    public var lifecycle: LifecycleEvent? {
        switch status {
        case .pending: return nil
        case .ready: return .completed(trackID: trackID)
        case .failed: return .failed(trackID: trackID)
        }
    }
}

public enum StatusOutcome: Equatable, Sendable {
    case reported(ServerStatus)
    case unavailable(RetryRefusal)
}
