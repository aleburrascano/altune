import AltuneDownload
import AltuneTelemetry

public enum DownloadEvents {
    public static func playable<Start: TrackPlayableStarts>(
        _ journey: Journey<Start>,
        end: EndReport
    ) -> ClientEvent? {
        guard case .ready(let stages) = end else { return nil }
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
        end: EndReport
    ) -> ClientEvent? {
        switch end {
        case .ready:
            ClientEvent.endAcquireFinished(journey: journey, playable: true, failed: false)
        case .failed:
            ClientEvent.endAcquireFinished(journey: journey, playable: false, failed: true)
        }
    }
}
