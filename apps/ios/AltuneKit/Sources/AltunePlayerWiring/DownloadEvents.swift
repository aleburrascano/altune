import AltuneDownload
import AltuneTelemetry

enum DownloadEvents {
    static func playable<Start: TrackPlayableStarts>(
        _ journey: Journey<Start>, _ stages: AcquisitionStages
    ) -> ClientEvent? {
        ClientEvent.endTrackPlayable(
            journey: journey,
            queueWaitMs: stages.queueWaitMilliseconds,
            searchMs: stages.searchMilliseconds,
            selectMs: stages.selectMilliseconds,
            downloadMs: stages.downloadMilliseconds,
            verifyMs: stages.verifyMilliseconds,
            tagMs: stages.tagMilliseconds,
            storeMs: stages.storeMilliseconds,
            updateTrackMs: stages.updateTrackMilliseconds)
    }

    static func finished<Start: AcquireFinishedStarts>(
        _ journey: Journey<Start>, _ end: EndReport
    ) -> ClientEvent? {
        switch end {
        case .ready(let stages):
            ClientEvent.endAcquireFinished(
                journey: journey, playable: true, failed: false, failureReason: .some(nil),
                queueWaitMs: .some(stages.queueWaitMilliseconds))
        case .failed(let reason, let stages):
            ClientEvent.endAcquireFinished(
                journey: journey, playable: false, failed: true, failureReason: wire(reason),
                queueWaitMs: .some(stages.queueWaitMilliseconds))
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
