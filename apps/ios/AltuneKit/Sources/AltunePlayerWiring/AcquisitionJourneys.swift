import AltuneDownload
import AltuneTelemetry

@MainActor
public final class AcquisitionJourneys {
    private let recorder: TelemetryRecorder
    private let playables = JourneyBook<Journey<TrackSaveRequestedStart>>()
    private let saves = JourneyBook<Journey<TrackSaveRequestedStart>>()
    private let retries = JourneyBook<Journey<RetryTappedStart>>()
    private let bars = JourneyBook<Journey<TrackSaveRequestedStart>>()
    private let namedEarly = JourneyBook<Bool>()

    public init(recorder: TelemetryRecorder) {
        self.recorder = recorder
    }

    public func clear() {
        playables.clear()
        saves.clear()
        retries.clear()
        bars.clear()
        namedEarly.clear()
    }

    public func stateChanged(_ source: StateSource) -> DownloadReporting.StateShown {
        let changed = recorder.prepare {
            ClientEvent.beginServerStateChanged(env: $0, source: Self.wire(source))
        }
        return { [recorder] matches in
            recorder.record(changed.event)
            recorder.record(
                ClientEvent.endStatusShown(
                    journey: changed.journey, shownMatchesServer: matches))
        }
    }

    private static func wire(_ source: StateSource) -> EventServerStateChangedSource {
        switch source {
        case .sse: .sse
        case .poll: .poll
        }
    }

    public func barShowsName(_ trackID: TrackID) {
        guard let journey = bars.take(trackID.value) else {
            namedEarly.hold(true, key: trackID.value)
            return
        }
        recorder.record(ClientEvent.endDownloadBarShowsTrackName(journey: journey))
    }

    public func saveRequested(
        _ trackID: TrackID,
        playable: Journey<TrackSaveRequestedStart>,
        finished: Journey<TrackSaveRequestedStart>,
        bar: Journey<TrackSaveRequestedStart>
    ) {
        if namedEarly.take(trackID.value) != nil {
            recorder.record(ClientEvent.endDownloadBarShowsTrackName(journey: bar))
        } else {
            bars.hold(bar, key: trackID.value)
        }
        playables.hold(playable, key: trackID.value)
        saves.hold(finished, key: trackID.value)
    }

    public func retried(_ trackID: TrackID, _ journey: Journey<RetryTappedStart>) {
        retries.hold(journey, key: trackID.value)
    }

    public func ending(_ trackID: TrackID) -> DownloadReporting.EndKnown {
        _ = namedEarly.take(trackID.value)
        let retry = retries.take(trackID.value)
        return { [self] news in
            switch news {
            case .ended(let end): ended(trackID, end, retry)
            case .stillRunning:
                guard let retry, !retries.contains(trackID.value) else { return }
                retries.hold(retry, key: trackID.value)
            }
        }
    }

    private func ended(_ trackID: TrackID, _ end: EndReport, _ retry: Journey<RetryTappedStart>?) {
        if case .ready(let stages) = end, let playable = playables.take(trackID.value) {
            recorder.record(DownloadEvents.playable(playable, stages))
        }
        if let save = saves.take(trackID.value) {
            recorder.record(DownloadEvents.finished(save, end))
        }
        if let retry { recorder.record(DownloadEvents.finished(retry, end)) }
    }
}
