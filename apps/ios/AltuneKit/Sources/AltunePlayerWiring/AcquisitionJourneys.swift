import AltuneDownload
import AltuneTelemetry

@MainActor
public final class AcquisitionJourneys {
    private typealias Ending = @MainActor (ServerStatus) -> [ClientEvent?]

    private let recorder: TelemetryRecorder
    private var open: [String: Ending] = [:]
    private var bars: [String: Journey<TrackSaveRequestedStart>] = [:]

    public init(recorder: TelemetryRecorder) {
        self.recorder = recorder
    }

    public func barShowsName(trackID: String) {
        guard let journey = bars.removeValue(forKey: trackID) else { return }
        recorder.record(ClientEvent.endDownloadBarShowsTrackName(journey: journey))
    }

    public func saveRequested(
        trackID: String,
        playable: Journey<TrackSaveRequestedStart>,
        finished: Journey<TrackSaveRequestedStart>,
        bar: Journey<TrackSaveRequestedStart>
    ) {
        bars[trackID] = bar
        open[trackID] = { status in
            [
                DownloadEvents.playable(playable, status: status),
                DownloadEvents.finished(finished, status: status),
            ]
        }
    }

    public func retried(trackID: String, journey: Journey<RetryTappedStart>) {
        open[trackID] = { status in [DownloadEvents.finished(journey, status: status)] }
    }

    public func settled(_ status: ServerStatus) {
        guard status.status != .pending, let ending = open.removeValue(forKey: status.trackID)
        else { return }
        for event in ending(status) { recorder.record(event) }
    }
}
