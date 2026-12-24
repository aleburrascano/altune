import AltuneShared
import Foundation

public enum QueryFailureSource: String, CaseIterable, Sendable {
    case search
    case unreleasedSearch = "unreleased_search"
    case suggest
    case history
    case recordHistory = "record_history"
    case clearHistory = "clear_history"
}

public struct RankedResult: Equatable, Sendable {
    public let kind: String
    public let provider: String?
    public let externalID: String?
    public let resultSignature: String?

    public init(kind: String, provider: String?, externalID: String?, resultSignature: String?) {
        self.kind = kind
        self.provider = provider
        self.externalID = externalID
        self.resultSignature = resultSignature
    }
}

public struct TappedResult: Equatable, Sendable {
    public let result: RankedResult
    public let confidence: String?

    public init(result: RankedResult, confidence: String?) {
        self.result = result
        self.confidence = confidence
    }
}

public struct LibraryAdd: Equatable, Sendable {
    public let provider: String?
    public let externalID: String?
    public let year: Int?
    public let resultSignature: String?

    public init(provider: String?, externalID: String?, year: Int?, resultSignature: String?) {
        self.provider = provider
        self.externalID = externalID
        self.year = year
        self.resultSignature = resultSignature
    }
}

public struct ProviderOutcome: Equatable, Sendable {
    public let provider: String
    public let status: String

    public init(provider: String, status: String) {
        self.provider = provider
        self.status = status
    }
}

public enum ListenSourceKind: String, Sendable {
    case library
    case preview
}

public struct ListenedTrack: Equatable, Sendable {
    public let sourceKind: ListenSourceKind
    public let trackID: String?
    public let surface: String?
    public let resultSignature: String?
    public let searchID: String?

    public init(
        sourceKind: ListenSourceKind,
        trackID: String?,
        surface: String?,
        resultSignature: String?,
        searchID: String?
    ) {
        self.sourceKind = sourceKind
        self.trackID = trackID
        self.surface = surface
        self.resultSignature = resultSignature
        self.searchID = searchID
    }
}

public enum DiscoveryEvents {
    public static func rank(of tapped: RankedResult, in ranked: [RankedResult]) -> Int {
        if let bySource = ranked.firstIndex(where: { sameSource($0, tapped) }) { return bySource }
        return ranked.firstIndex(where: { sameSignature(tapped, $0) }) ?? -1
    }

    public static func resultClicked(
        searchID: String?, tapped: TappedResult, rowPosition: Int, ranked: [RankedResult]
    ) -> ClientEvent {
        let rank = rank(of: tapped.result, in: ranked)
        return ClientEvent.buildResultClicked(
            kind: EventResultClickedKind(rawValue: tapped.result.kind),
            confidence: tapped.confidence.flatMap(EventResultClickedConfidence.init(rawValue:)),
            provider: tapped.result.provider.flatMap(EventProviderID.init),
            externalID: tapped.result.externalID.flatMap(EventExternalID.init),
            resultSignature: signature(tapped.result.resultSignature),
            position: rank >= 0 ? rank : rowPosition,
            searchID: present(searchID))
    }

    public static func libraryAdd(searchID: String?, added: LibraryAdd) -> ClientEvent {
        ClientEvent.buildLibraryAdd(
            provider: added.provider.flatMap(EventProviderID.init),
            externalID: added.externalID.flatMap(EventExternalID.init),
            resultSignature: signature(added.resultSignature),
            year: added.year,
            searchID: present(searchID))
    }

    public static func wrongAlbumPayload(_ report: RankedResult) -> Payload {
        var payload: Payload = [
            "kind": .string(report.kind),
            "provider": text(report.provider),
            "external_id": text(report.externalID),
        ]
        addSignature(report.resultSignature, to: &payload)
        return payload
    }

    public static func searchFailed(
        source: QueryFailureSource, kind: ErrorKind, status: Int?, correlationID: String?
    ) -> ClientEvent? {
        guard kind != .cancelled else { return nil }
        let event = ClientEvent.buildSearchFailed(
            source: EventSearchFailedSource(rawValue: source.rawValue), status: omitted(status))
        guard let correlationID else { return event }
        return event.withPayloadValue("correlation_id", .string(correlationID))
    }

    public static func searchDegraded(
        searchID: String?, resultCount: Int, providers: [ProviderOutcome]
    ) -> ClientEvent {
        let degraded = providers.filter { $0.status != "ok" }.map {
            EventSearchDegradedDegradedProvidersRow(
                provider: EventProviderID($0.provider),
                status: EventProviderStatusID($0.status))
        }
        return ClientEvent.buildSearchDegraded(
            resultCount: resultCount, degradedProviders: degraded, searchID: present(searchID))
    }

    public static func listen(
        _ type: ListenSignalType, track: ListenedTrack, dwellMs: Double?
    ) -> ClientEvent {
        let source = EventPlaySourceKind(rawValue: track.sourceKind.rawValue)
        let trackID = track.trackID.flatMap(EventTrackID.init)
        let surface = track.surface.flatMap(EventSurfaceID.init)
        let signature = signature(track.resultSignature)
        let dwell = omitted(dwellMs.map { Int($0.rounded(.toNearestOrAwayFromZero)) })
        let searchID = present(track.searchID)
        switch type {
        case .play:
            return ClientEvent.buildPlay(
                sourceKind: source, trackID: trackID, surface: surface,
                resultSignature: signature, dwellMs: dwell, searchID: searchID)
        case .skip:
            return ClientEvent.buildSkip(
                sourceKind: source.flatMap { EventSkipSourceKind(rawValue: $0.rawValue) },
                trackID: trackID, surface: surface, resultSignature: signature,
                dwellMs: dwell, searchID: searchID)
        case .completed:
            return ClientEvent.buildCompleted(
                sourceKind: source.flatMap { EventCompletedSourceKind(rawValue: $0.rawValue) },
                trackID: trackID, surface: surface, resultSignature: signature,
                dwellMs: dwell, searchID: searchID)
        }
    }

    private static func signature(_ value: String?) -> String?? {
        isPresent(value) ? omitted(value) : nil
    }

    private static func omitted<Value>(_ value: Value?) -> Value?? {
        value.map { Optional($0) }
    }

    private static func isPresent(_ value: String?) -> Bool {
        value.map { !$0.isEmpty } ?? false
    }

    private static func present(_ value: String?) -> String? {
        isPresent(value) ? value : nil
    }

    private static func text(_ value: String?) -> JSONValue {
        value.map(JSONValue.string) ?? .null
    }

    private static func addSignature(_ signature: String?, to payload: inout Payload) {
        if let signature, !signature.isEmpty { payload["result_signature"] = .string(signature) }
    }

    private static func hasSource(_ result: RankedResult) -> Bool {
        result.provider != nil && isPresent(result.externalID)
    }

    private static func sameSource(_ first: RankedResult, _ second: RankedResult) -> Bool {
        first.kind == second.kind && hasSource(first) && hasSource(second)
            && first.provider == second.provider && first.externalID == second.externalID
    }

    private static func sameSignature(_ first: RankedResult, _ second: RankedResult) -> Bool {
        isPresent(first.resultSignature) && first.resultSignature == second.resultSignature
    }
}
