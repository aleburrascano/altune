import AltuneDownload
import AltuneTelemetry

@MainActor
public final class AcquisitionJourneys {
    private typealias Ending = @MainActor (ServerStatus) -> [ClientEvent?]

    private let recorder: TelemetryRecorder
    private var open: [String: Ending] = [:]

    public init(recorder: TelemetryRecorder) {
        self.recorder = recorder
    }

    public func saveRequested(
        trackID: String,
        playable: Journey<TrackSaveRequestedStart>,
        finished: Journey<TrackSaveRequestedStart>
    ) {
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
