import AltuneDownload
import AltuneTelemetry

@MainActor
public final class AcquisitionJourneys {
    private typealias Ending = @MainActor (EndReport) -> [ClientEvent?]

    private let recorder: TelemetryRecorder
    private let open = JourneyBook<Ending>()
    private let bars = JourneyBook<Journey<TrackSaveRequestedStart>>()
    private let namedEarly = JourneyBook<Bool>()

    public init(recorder: TelemetryRecorder) {
        self.recorder = recorder
    }

    public func clear() {
        open.clear()
        bars.clear()
        namedEarly.clear()
    }

    public func stateChanged(_ source: DownloadsService.StateSource) -> @MainActor (Bool) -> Void {
        let started = recorder.begin {
            ClientEvent.beginServerStateChanged(env: $0, source: Self.wire(source))
        }
        return { [recorder] matches in
            recorder.record(
                ClientEvent.endStatusShown(journey: started, shownMatchesServer: matches))
        }
    }

    private static func wire(
        _ source: DownloadsService.StateSource
    ) -> EventServerStateChangedSource {
        switch source {
        case .sse: .sse
        case .poll: .poll
        }
    }

    public func barShowsName(trackID: String) {
        guard let journey = bars.take(trackID) else {
            namedEarly.hold(true, key: trackID)
            return
        }
        recorder.record(ClientEvent.endDownloadBarShowsTrackName(journey: journey))
    }

    public func saveRequested(
        trackID: String,
        playable: Journey<TrackSaveRequestedStart>,
        finished: Journey<TrackSaveRequestedStart>,
        bar: Journey<TrackSaveRequestedStart>
    ) {
        if namedEarly.take(trackID) != nil {
            recorder.record(ClientEvent.endDownloadBarShowsTrackName(journey: bar))
        } else {
            bars.hold(bar, key: trackID)
        }
        open.hold(
            { end in
                [
                    DownloadEvents.playable(playable, end: end),
                    DownloadEvents.finished(finished, end: end),
                ]
            }, key: trackID)
    }

    public func retried(trackID: String, journey: Journey<RetryTappedStart>) {
        open.hold({ end in [DownloadEvents.finished(journey, end: end)] }, key: trackID)
    }

    public func settled(_ trackID: TrackID, _ end: EndReport) {
        guard let ending = open.take(trackID.value) else { return }
        for event in ending(end) { recorder.record(event) }
    }
}
