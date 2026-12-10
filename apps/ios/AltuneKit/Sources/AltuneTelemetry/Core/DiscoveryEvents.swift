import Foundation

public enum QueryFailureSource: String, CaseIterable, Sendable {
    case search
    case unreleasedSearch = "unreleased_search"
    case suggest
    case history
    case recordHistory = "record_history"
    case clearHistory = "clear_history"
}

/// A result as the click and rank rules see it.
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
    public let title: String
    public let subtitle: String?
    public let confidence: String?

    public init(result: RankedResult, title: String, subtitle: String?, confidence: String?) {
        self.result = result
        self.title = title
        self.subtitle = subtitle
        self.confidence = confidence
    }
}

public struct LibraryAdd: Equatable, Sendable {
    public let title: String
    public let artist: String
    public let album: String?
    public let year: Int?
    public let resultSignature: String?

    public init(
        title: String,
        artist: String,
        album: String?,
        year: Int?,
        resultSignature: String?
    ) {
        self.title = title
        self.artist = artist
        self.album = album
        self.year = year
        self.resultSignature = resultSignature
    }
}

public struct WrongAlbum: Equatable, Sendable {
    public let kind: String
    public let title: String
    public let subtitle: String?
    public let album: String?
    public let resultSignature: String?

    public init(
        kind: String, title: String, subtitle: String?, album: String?, resultSignature: String?
    ) {
        self.kind = kind
        self.title = title
        self.subtitle = subtitle
        self.album = album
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
    public let title: String
    public let artist: String
    public let sourceKind: ListenSourceKind
    public let trackID: String?
    public let surface: String?
    public let resultSignature: String?
    public let searchID: String?

    public init(
        title: String,
        artist: String,
        sourceKind: ListenSourceKind,
        trackID: String?,
        surface: String?,
        resultSignature: String?,
        searchID: String?
    ) {
        self.title = title
        self.artist = artist
        self.sourceKind = sourceKind
        self.trackID = trackID
        self.surface = surface
        self.resultSignature = resultSignature
        self.searchID = searchID
    }
}

/// The discovery events, with the payload keys the server reads. Held to
/// `packages/test-cases/telemetry/discovery-events.json`.
public enum DiscoveryEvents {
    /// Where a tapped result sits in the whole ranked list, or -1. The same kind and source wins;
    /// otherwise the same signature does. An empty source id or signature never matches.
    public static func rank(of tapped: RankedResult, in ranked: [RankedResult]) -> Int {
        if let bySource = ranked.firstIndex(where: { sameSource($0, tapped) }) { return bySource }
        return ranked.firstIndex(where: { sameSignature(tapped, $0) }) ?? -1
    }

    public static func resultClicked(
        searchID: String?, tapped: TappedResult, rowPosition: Int, ranked: [RankedResult]
    ) -> ClientEvent {
        let rank = rank(of: tapped.result, in: ranked)
        var payload: Payload = [
            "kind": .string(tapped.result.kind),
            "title": .string(tapped.title),
            "subtitle": text(tapped.subtitle),
            "confidence": text(tapped.confidence),
            "provider": text(tapped.result.provider),
            "position": .int(rank >= 0 ? rank : rowPosition),
        ]
        addSignature(tapped.result.resultSignature, to: &payload)
        return ClientEvent(type: .resultClicked, searchID: present(searchID), payload: payload)
    }

    public static func libraryAdd(searchID: String?, added: LibraryAdd) -> ClientEvent {
        var payload: Payload = [
            "title": .string(added.title),
            "artist": .string(added.artist),
            "album": text(added.album),
            "year": added.year.map(JSONValue.int) ?? .null,
        ]
        addSignature(added.resultSignature, to: &payload)
        return ClientEvent(type: .libraryAdd, searchID: present(searchID), payload: payload)
    }

    public static func wrongAlbumPayload(_ report: WrongAlbum) -> Payload {
        var payload: Payload = [
            "kind": .string(report.kind),
            "title": .string(report.title),
            "subtitle": text(report.subtitle),
            "album": text(report.album),
        ]
        addSignature(report.resultSignature, to: &payload)
        return payload
    }

    /// Nothing for a cancelled call. `status` and `correlationID` are the refusal's, when the
    /// failure was an API refusal.
    public static func searchFailed(
        source: QueryFailureSource, kind: ErrorKind, status: Int?, correlationID: String?
    ) -> ClientEvent? {
        guard kind != .cancelled else { return nil }
        var payload: Payload = ["source": .string(source.rawValue)]
        if let status { payload["status"] = .int(status) }
        if let correlationID { payload["correlationId"] = .string(correlationID) }
        return ClientEvent(type: .searchFailed, payload: payload)
    }

    public static func searchDegraded(
        searchID: String?, resultCount: Int, providers: [ProviderOutcome]
    ) -> ClientEvent {
        let degraded: [JSONValue] = providers.filter { $0.status != "ok" }.map {
            .object(["provider": .string($0.provider), "status": .string($0.status)])
        }
        return ClientEvent(
            type: .searchDegraded, searchID: present(searchID),
            payload: ["result_count": .int(resultCount), "degraded_providers": .array(degraded)])
    }

    public static func listen(
        _ type: ListenSignalType, track: ListenedTrack, dwellMs: Double?
    ) -> ClientEvent {
        var payload: Payload = [
            "title": .string(track.title),
            "artist": .string(track.artist),
            "source_kind": .string(track.sourceKind.rawValue),
            "track_id": text(track.trackID),
            "surface": text(track.surface),
        ]
        addSignature(track.resultSignature, to: &payload)
        if let dwellMs { payload["dwell_ms"] = .number(dwellMs.rounded(.toNearestOrAwayFromZero)) }
        let searchID = present(track.searchID)
        return ClientEvent(type: type.eventType, searchID: searchID, payload: payload)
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
