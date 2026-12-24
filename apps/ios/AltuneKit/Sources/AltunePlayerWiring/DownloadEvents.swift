import AltuneDownload
import AltuneTelemetry

enum DownloadEvents {
    static func playable<Start: TrackPlayableStarts>(
        _ journey: Journey<Start>, _ stages: AcquisitionStages
    ) -> ClientEvent? {
        ClientEvent.endTrackPlayable(
            journey: journey,
            queueWaitMs: stages.queueWaitMs,
            searchMs: stages.searchMs,
            selectMs: stages.selectMs,
            downloadMs: stages.downloadMs,
            verifyMs: stages.verifyMs,
            tagMs: stages.tagMs,
            storeMs: stages.storeMs,
            updateTrackMs: stages.updateTrackMs)
    }

    static func finished<Start: AcquireFinishedStarts>(
        _ journey: Journey<Start>, _ end: EndReport
    ) -> ClientEvent? {
        switch end {
        case .ready(let stages):
            ClientEvent.endAcquireFinished(
                journey: journey, playable: true, failed: false, failureReason: .some(nil),
                queueWaitMs: .some(stages.queueWaitMs))
        case .failed(let reason, let stages):
            ClientEvent.endAcquireFinished(
                journey: journey, playable: false, failed: true, failureReason: wire(reason),
                queueWaitMs: .some(stages.queueWaitMs))
        }
    }

    private static func wire(_ reason: ErrorReason) -> EventAcquireFinishedFailureReason {
        switch reason {
        case .noMatchFound: .noSource
        case .noConfidentMatch: .rejectedAllCandidates
        case .sourceUnavailable: .sourceBlocked
        case .storageFailed: .storeError
        case .downloadFailed, .acquisitionCancelled, .acquisitionRefused, .unknown: .other
        }
    }
}
