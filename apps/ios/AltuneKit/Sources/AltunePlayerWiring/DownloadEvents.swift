import AltuneDownload
import AltuneTelemetry

public enum DownloadEvents {
    public static func playable<Start: TrackPlayableStarts>(
        _ journey: Journey<Start>,
        status: ServerStatus
    ) -> ClientEvent? {
        guard status.status == .ready else { return nil }
        let stages = status.stages ?? AcquisitionStages()
        return ClientEvent.endTrackPlayable(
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

    public static func finished<Start: AcquireFinishedStarts>(
        _ journey: Journey<Start>,
        status: ServerStatus
    ) -> ClientEvent? {
        switch status.status {
        case .ready:
            return ClientEvent.endAcquireFinished(journey: journey, playable: true, failed: false)
        case .failed:
            return ClientEvent.endAcquireFinished(journey: journey, playable: false, failed: true)
        case .pending:
            return nil
        }
    }
}
