import AltuneSearch
import AltuneTelemetry

private struct SaveJourneys {
    let playable: Journey<TrackSaveRequestedStart>
    let finished: Journey<TrackSaveRequestedStart>
}

private struct AddJourneys {
    let created: Journey<AddTappedStart>
    let shown: Journey<AddTappedStart>
}

@MainActor
public final class SearchEvents {
    private let recorder: TelemetryRecorder
    private let acquisitions: AcquisitionJourneys
    private var search: Journey<SearchSubmittedStart>?
    private var adds: [String: AddJourneys] = [:]
    private var saves: [String: SaveJourneys] = [:]

    public init(recorder: TelemetryRecorder, acquisitions: AcquisitionJourneys) {
        self.recorder = recorder
        self.acquisitions = acquisitions
    }

    public func submitted(_ journey: Journey<SearchSubmittedStart>) {
        search = journey
    }

    public func added(key: String, journey: Journey<AddTappedStart>) {
        let shown = recorder.companion(of: journey) { ClientEvent.beginAddTapped(env: $0) }
        adds[key] = AddJourneys(created: journey, shown: shown)
    }

    public var signals: SearchSignals {
        SearchSignals(
            resultsShown: { [self] searchID, results in resultsShown(searchID, results) },
            saveRequested: { [self] key in saveRequested(key) },
            trackCreated: { [self] key, trackID in trackCreated(key, trackID) },
            retryRequested: { [self] trackID in retryRequested(trackID) },
            typedSearch: { [self] in
                submitted(recorder.begin { ClientEvent.beginSearchSubmitted(env: $0) })
            },
            rowShowsAdded: { [self] key in rowShowsAdded(key) })
    }

    private func rowShowsAdded(_ key: String) {
        guard let pair = adds.removeValue(forKey: key) else { return }
        recorder.record(ClientEvent.endRowShowsAdded(journey: pair.shown))
    }

    private func resultsShown(_ searchID: String, _ results: [ShownResult]) {
        guard let journey = search else { return }
        search = nil
        recorder.record(
            Impressions.event(
                journey: journey, searchID: searchID,
                hits: results.map {
                    ImpressionHit(
                        resultSignature: $0.resultSignature, provider: $0.provider,
                        confidence: $0.confidence)
                }))
    }

    private func saveRequested(_ key: String) {
        let playable = recorder.begin { ClientEvent.beginTrackSaveRequested(env: $0) }
        let finished = recorder.companion(of: playable) {
            ClientEvent.beginTrackSaveRequested(env: $0)
        }
        saves[key] = SaveJourneys(playable: playable, finished: finished)
    }

    private func trackCreated(_ key: String, _ trackID: String) {
        if let pair = saves.removeValue(forKey: key) {
            acquisitions.saveRequested(
                trackID: trackID, playable: pair.playable, finished: pair.finished)
        }
        if let pair = adds[key] {
            recorder.record(
                ClientEvent.endTrackCreatedResponse(journey: pair.created, confirmed: true))
        }
    }

    private func retryRequested(_ trackID: String) {
        let journey = recorder.begin { ClientEvent.beginRetryTapped(env: $0) }
        acquisitions.retried(trackID: trackID, journey: journey)
    }
}
