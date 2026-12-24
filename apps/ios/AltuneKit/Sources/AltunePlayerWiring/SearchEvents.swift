import AltuneDownload
import AltuneSearch
import AltuneTelemetry

private struct AddJourneys {
    let created: Journey<AddTappedStart>
    let shown: Journey<AddTappedStart>
    let busyShown: @Sendable () -> Void
}

@MainActor
public final class SearchEvents {
    private static let suggestKey = "suggest"

    private let recorder: TelemetryRecorder
    private let acquisitions: AcquisitionJourneys
    private let details: DetailJourneys
    private let searches = JourneyBook<Journey<SearchSubmittedStart>>()
    private let shownResults = JourneyBook<Journey<ResultsShownStart>>()
    private let adds = JourneyBook<AddJourneys>()
    private let rows = JourneyBook<Journey<TrackSaveRequestedStart>>()
    private let suggestions = JourneyBook<Journey<SuggestRequestedStart>>()
    private let suggestionsOpen = JourneyBook<Journey<SuggestionsShownStart>>()
    private static let listingsKept = 16

    private var listings: [String: [ShownResult]] = [:]
    private var listingOrder: [String] = []

    private let reportError: @Sendable (ErrorFacts, ClientErrorSource) -> Void

    public init(
        recorder: TelemetryRecorder,
        acquisitions: AcquisitionJourneys,
        reportError: @escaping @Sendable (ErrorFacts, ClientErrorSource) -> Void = { _, _ in }
    ) {
        self.recorder = recorder
        self.acquisitions = acquisitions
        self.reportError = reportError
        details = DetailJourneys(recorder: recorder)
    }

    public static func subject(of hit: Hit) -> String {
        let source = hit.sources.first
        return "\(source?.provider.name ?? ""):\(source?.externalID.value ?? "")"
    }

    public func clear() {
        searches.clear()
        shownResults.clear()
        adds.clear()
        rows.clear()
        suggestions.clear()
        suggestionsOpen.clear()
        listings.removeAll()
        listingOrder.removeAll()
        details.clear()
    }

    public func submitted(_ journey: Journey<SearchSubmittedStart>) {
        searches.hold(journey, key: "search")
    }

    public func added(_ hit: Hit, journey: Journey<AddTappedStart>) {
        added(key: hit.saveKey, journey: journey)
    }

    public func added(key: SaveKey, journey: Journey<AddTappedStart>) {
        let shown = recorder.companion(of: journey) { ClientEvent.beginAddTapped(env: $0) }
        adds.hold(
            AddJourneys(
                created: journey, shown: shown, busyShown: shown.startTimer(.tapToStateMs)),
            key: key.value)
    }

    public func resultTapped(_ journey: Journey<ResultTappedStart>, hit: Hit, searchID: SearchID?) {
        details.resultTapped(journey, subject: Self.subject(of: hit), searchID: searchID?.value)
    }

    public func resultPicked(hit: Hit, position: Int, wasTopResult: Bool, searchID: SearchID?) {
        let searchID = searchID?.value
        recordPick(
            hit: hit, position: position, wasTopResult: wasTopResult, via: .click,
            searchID: searchID)
        guard let searchID, let shown = shownResults.take(searchID) else { return }
        recorder.record(
            ClientEvent.endSearchEnded(journey: shown, noPick: false, searchID: searchID))
    }

    private func recordPick(
        hit: Hit, position: Int, wasTopResult: Bool, via: EventResultPickedVia, searchID: String?
    ) {
        recorder.record(
            ClientEvent.buildResultPicked(
                position: position,
                kind: EventResultPickedKind(rawValue: EventSpelling.kind(hit.kind)).map {
                    .some($0)
                },
                wasTopResult: wasTopResult,
                via: via,
                resultSignature: hit.resultSignature.map { .some($0.value) },
                searchID: searchID))
    }

    private func resultsListed(_ searchID: String, _ results: [ShownResult]) {
        listings[searchID] = results
        listingOrder.removeAll { $0 == searchID }
        listingOrder.append(searchID)
        while listingOrder.count > Self.listingsKept {
            listings[listingOrder.removeFirst()] = nil
        }
    }

    private func resultAdded(_ hit: Hit, _ searchID: String) {
        guard let results = listings[searchID],
            let position = results.firstIndex(where: { Self.matches($0, hit) })
        else { return }
        recordPick(
            hit: hit, position: position, wasTopResult: results[position].isTop,
            via: .libraryAdd, searchID: searchID)
    }

    private static func matches(_ shown: ShownResult, _ hit: Hit) -> Bool {
        if let signature = shown.resultSignature, signature == hit.resultSignature { return true }
        guard let externalID = shown.externalID else { return false }
        return hit.sources.contains {
            $0.provider == shown.provider && $0.externalID == externalID
        }
    }

    public func detailShown(hit: Hit, kind: EventDetailShownKind) {
        details.shown(subject: Self.subject(of: hit), kind: kind)
    }

    public func listShown(
        _ list: ListView, settles kind: EventDetailSettledContentKind?, on hit: Hit?
    ) {
        guard let kind, let hit, let settlement = DetailSettlement(kind: kind, list: list)
        else { return }
        detailSettled(hit: hit, settlement)
    }

    public func detailSettled(hit: Hit, _ settlement: DetailSettlement) {
        details.settled(subject: Self.subject(of: hit), settlement)
    }

    public func detailLeft(hit: Hit) {
        details.left(subject: Self.subject(of: hit))
    }

    public var signals: SearchSignals {
        SearchSignals {
            $0.resultsShown = { [self] searchID, results in resultsShown(searchID.value, results) }
            $0.trackCreated = { [self] key, trackID in trackCreated(key.value, trackID.value) }
            $0.addFailed = { [self] key, failure in addFailed(key.value, failure) }
            $0.retryRequested = { [self] trackID in retryRequested(trackID.value) }
            $0.typedSearch = { [self] in
                submitted(recorder.begin { ClientEvent.beginSearchSubmitted(env: $0) })
            }
            $0.rowShowsAdded = { [self] key in rowShowsAdded(key.value) }
            $0.suggestRequested = { [self] in suggestRequested() }
            $0.suggestionsShown = { [self] in suggestionsShown() }
            $0.suggestionPicked = { [self] position in suggestionPicked(position) }
            $0.searchLeft = { [self] searchID in searchLeft(searchID.value) }
            $0.pageRequested = { [self] searchID in pageRequested(searchID?.value) }
            $0.historyRead = { [self] reappeared, afterClear in
                recorder.record(
                    ClientEvent.buildSearchHistoryRead(
                        reappeared: reappeared, afterClear: afterClear))
            }
            $0.rowShowsBusy = { [self] key in rowShowsBusy(key.value) }
            $0.resultsListed = { [self] searchID, results in resultsListed(searchID.value, results)
            }
            $0.resultAdded = { [self] hit, searchID in resultAdded(hit, searchID.value) }
            $0.failed = { [reportError] work, about, failure in
                let place = about.map { " for \($0.text)" } ?? ""
                reportError(
                    ErrorFacts(message: "search \(work.rawValue) failed\(place): \(failure)"),
                    work.isWrite ? .mutation : .query)
            }
        }
    }

    private func resultsShown(_ searchID: String, _ results: [ShownResult]) {
        guard let journey = searches.take("search") else { return }
        recorder.record(
            Impressions.event(
                journey: journey, searchID: searchID,
                hits: results.map {
                    ImpressionHit(
                        resultSignature: $0.resultSignature?.value, provider: $0.provider?.name,
                        confidence: $0.confidence)
                }))
        let open = recorder.companion(of: journey) { ClientEvent.beginResultsShown(env: $0) }
        shownResults.hold(open, key: searchID)
    }

    private func searchLeft(_ searchID: String) {
        guard let shown = shownResults.take(searchID) else { return }
        recorder.record(
            ClientEvent.endSearchEnded(journey: shown, noPick: true, searchID: searchID))
    }

    private func suggestRequested() {
        suggestions.hold(
            recorder.begin { ClientEvent.beginSuggestRequested(env: $0) }, key: Self.suggestKey)
    }

    private func suggestionsShown() {
        guard let requested = suggestions.take(Self.suggestKey) else { return }
        recorder.record(ClientEvent.endSuggestionsShown(journey: requested))
        let open = recorder.companion(of: requested) {
            ClientEvent.beginSuggestionsShown(env: $0)
        }
        suggestionsOpen.hold(open, key: Self.suggestKey)
    }

    private func suggestionPicked(_ position: Int) {
        guard let open = suggestionsOpen.take(Self.suggestKey) else { return }
        recorder.record(
            ClientEvent.endSuggestionPicked(journey: open, picked: true, pickedPosition: position))
    }

    private func pageRequested(_ searchID: String?) -> SignalFinish {
        let started = recorder.begin {
            ClientEvent.beginScrolledToEndOfPage(env: $0, searchID: searchID)
        }
        return { [recorder] in recorder.record(ClientEvent.endNextPageShown(journey: started)) }
    }

    private func rowShowsBusy(_ key: String) {
        guard let pair = adds.take(key) else { return }
        pair.busyShown()
        adds.hold(pair, key: key)
    }

    private func rowShowsAdded(_ key: String) {
        if let pair = adds.take(key) {
            recorder.record(ClientEvent.endRowShowsAdded(journey: pair.shown))
        }
        if let row = rows.take(key) {
            recorder.record(ClientEvent.endTrackRowShown(journey: row))
        }
    }

    private func trackCreated(_ key: String, _ trackID: String) {
        let playable = recorder.begin { ClientEvent.beginTrackSaveRequested(env: $0) }
        let finished = companion(of: playable)
        let bar = companion(of: playable)
        rows.hold(companion(of: playable), key: key)
        acquisitions.saveRequested(
            AltuneDownload.TrackID(trackID), playable: playable, finished: finished, bar: bar)
        if let pair = adds.take(key) {
            recorder.record(
                ClientEvent.endTrackCreatedResponse(
                    journey: pair.created, confirmed: true, rollbackReason: .noneValue))
            adds.hold(pair, key: key)
        }
    }

    private func addFailed(_ key: String, _ failure: AddFailure) {
        guard let pair = adds.take(key) else { return }
        guard failure != .cancelled else { return }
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
        case .server, .cancelled: .server
        case .rejected: .rejected
        }
    }

    private func retryRequested(_ trackID: String) {
        let journey = recorder.begin { ClientEvent.beginRetryTapped(env: $0) }
        acquisitions.retried(AltuneDownload.TrackID(trackID), journey)
    }
}
