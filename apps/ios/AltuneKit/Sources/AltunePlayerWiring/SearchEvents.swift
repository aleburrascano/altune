import AltuneSearch
import AltuneTelemetry

private struct AddJourneys {
    let created: Journey<AddTappedStart>
    let shown: Journey<AddTappedStart>
}

private struct OpenedDetail {
    let journey: Journey<ResultTappedStart>
    let searchID: String?
}

@MainActor
public final class SearchEvents {
    private let recorder: TelemetryRecorder
    private let acquisitions: AcquisitionJourneys
    private var search: Journey<SearchSubmittedStart>?
    private var detail: OpenedDetail?
    private var adds: [String: AddJourneys] = [:]
    private var rows: [String: Journey<TrackSaveRequestedStart>] = [:]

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

    public func resultTapped(_ journey: Journey<ResultTappedStart>, searchID: String?) {
        detail = OpenedDetail(journey: journey, searchID: searchID)
    }

    public func detailShown(kind: EventDetailShownKind) {
        guard let opened = detail else { return }
        detail = nil
        recorder.record(
            ClientEvent.endDetailShown(
                journey: opened.journey, kind: kind, searchID: opened.searchID))
    }

    public var signals: SearchSignals {
        SearchSignals(
            resultsShown: { [self] searchID, results in resultsShown(searchID, results) },
            trackCreated: { [self] key, trackID in trackCreated(key, trackID) },
            addFailed: { [self] key, failure in addFailed(key, failure) },
            retryRequested: { [self] trackID in retryRequested(trackID) },
            typedSearch: { [self] in
                submitted(recorder.begin { ClientEvent.beginSearchSubmitted(env: $0) })
            },
            rowShowsAdded: { [self] key in rowShowsAdded(key) })
    }

    private func rowShowsAdded(_ key: String) {
        if let pair = adds.removeValue(forKey: key) {
            recorder.record(ClientEvent.endRowShowsAdded(journey: pair.shown))
        }
        if let row = rows.removeValue(forKey: key) {
            recorder.record(ClientEvent.endTrackRowShown(journey: row))
        }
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

    private func trackCreated(_ key: String, _ trackID: String) {
        let playable = recorder.begin { ClientEvent.beginTrackSaveRequested(env: $0) }
        let finished = companion(of: playable)
        let bar = companion(of: playable)
        rows[key] = companion(of: playable)
        acquisitions.saveRequested(
            trackID: trackID, playable: playable, finished: finished, bar: bar)
        if let pair = adds[key] {
            recorder.record(
                ClientEvent.endTrackCreatedResponse(
                    journey: pair.created, confirmed: true, rollbackReason: .noneValue))
        }
    }

    private func addFailed(_ key: String, _ failure: AddFailure) {
        guard let pair = adds.removeValue(forKey: key) else { return }
        recorder.record(
            ClientEvent.endTrackCreatedResponse(
                journey: pair.created, confirmed: false, rollbackReason: Self.reason(failure)))
    }

    private func companion(
        of journey: Journey<TrackSaveRequestedStart>
    ) -> Journey<TrackSaveRequestedStart> {
        recorder.companion(of: journey) { ClientEvent.beginTrackSaveRequested(env: $0) }
    }

    private static func reason(_ failure: AddFailure) -> EventTrackCreatedResponseRollbackReason {
        switch failure {
        case .network: .network
        case .server: .server
        case .rejected: .rejected
        }
    }

    private func retryRequested(_ trackID: String) {
        let journey = recorder.begin { ClientEvent.beginRetryTapped(env: $0) }
        acquisitions.retried(trackID: trackID, journey: journey)
    }
}
