import AltuneAPI
import Foundation

typealias Wire = Components.Schemas

enum WireMapping {
    static func page(_ wire: Wire.DiscoverySearchResponse) -> SearchPage {
        SearchPage(
            query: wire.query,
            offset: wire.offset,
            hasMore: wire.hasMore,
            isPartial: wire.partial,
            searchID: id(wire.searchId),
            correctedQuery: wire.correctedQuery,
            originalQuery: wire.originalQuery,
            topResult: wire.topResult.map(hit),
            sections: wire.sections.map(section),
            results: wire.results.map(hit)
        )
    }

    static func section(_ wire: Wire.ResultSectionDTO) -> HitSection {
        HitSection(kind: kind(wire.kind), hasMore: wire.hasMore, items: wire.items.map(hit))
    }

    static func hit(_ wire: Wire.SearchResultDTO) -> Hit {
        let extras = wire.extras
        return Hit(
            kind: kind(wire.kind),
            title: wire.title,
            subtitle: wire.subtitle,
            imageURL: webURL(wire.imageUrl),
            identityKey: id(wire.identityKey),
            favoriteKey: id(wire.favoriteKey),
            sources: wire.sources.compactMap(source),
            year: extras.year,
            durationSeconds: extras.duration,
            explicit: extras.explicit,
            album: extras.album,
            isrc: extras.isrc,
            genre: extras.genre,
            mbid: extras.mbid,
            trackNumber: extras.trackNumber,
            previewURL: webURL(extras.previewUrl),
            featuredArtists: (extras.featuredArtists ?? []).map(\.name),
            trackCount: extras.trackCount,
            recordType: recordType(extras.recordType),
            ownership: ownership(extras),
            ownedCount: extras.ownedCount,
            resultSignature: id(wire.resultSignature),
            confidence: Confidence(rawValue: wire.confidence.rawValue)
        )
    }

    static func audioLinks(_ wire: [Wire.AudioLinkDTO]) -> [HitSource] {
        wire.compactMap { link in
            guard link.provider != .unknown, !link.externalId.isEmpty, !link.url.isEmpty else {
                return nil
            }
            return HitSource(
                provider: link.provider.rawValue, externalID: ExternalID(link.externalId))
        }
    }

    static func kind(_ wire: Wire.ResultKindName) -> HitKind {
        switch wire {
        case .track:
            return .track
        case .album:
            return .album
        case .artist:
            return .artist
        case .playlist:
            return .playlist
        case .unknown:
            return .other
        }
    }

    static func suggestionKind(_ wire: Wire.SpellingHintsKind) -> SuggestionKind {
        switch wire {
        case .artist:
            return .artist
        case .track:
            return .track
        case .album:
            return .album
        case .query:
            return .query
        }
    }

    static func status(_ wire: Wire.AcquisitionStatusName) -> OwnedStatus {
        switch wire {
        case .pending:
            return .pending
        case .ready:
            return .ready
        case .failed:
            return .failed
        }
    }

    static func hitList(_ wire: Wire.ContentFetchResponseDTO) -> HitList {
        HitList(items: wire.items.map(hit), outcome: outcome(wire.status))
    }

    static func webURL(_ text: String?) -> URL? {
        guard let text, let url = URL(string: text), let scheme = url.scheme?.lowercased(),
            scheme == "https" || scheme == "http", url.host?.isEmpty == false
        else { return nil }
        return url
    }

    static func source(_ wire: Wire.SourceRefDTO) -> HitSource? {
        guard wire.provider != .unknown else { return nil }
        return HitSource(provider: wire.provider.rawValue, externalID: ExternalID(wire.externalId))
    }

    static func recordType(_ wire: Wire.RecordType?) -> RecordType {
        switch wire {
        case .album:
            return .album
        case .single:
            return .single
        case .ep:
            return .extendedPlay
        case .compilation:
            return .compilation
        case ._empty_, nil:
            return .unknown
        }
    }

    static func ownership(_ extras: Wire.ExtrasDTO) -> Ownership? {
        guard let trackID: TrackID = id(extras.ownedTrackId) else { return nil }
        let status = extras.ownedAcquisitionStatus.map(status) ?? .unknown
        return Ownership(trackID: trackID, status: status)
    }

    static func outcome(_ wire: Wire.ProviderStatusName) -> ProviderOutcome {
        switch wire {
        case .ok:
            return .answered
        case .pending:
            return .pending
        case .timeout, .error, .rateLimited, .circuitOpen:
            return .failed
        }
    }

    static func id<Kind>(_ text: String?) -> Identifier<Kind>? {
        nonEmpty(text).map(Identifier.init)
    }

    static func nonEmpty(_ text: String?) -> String? {
        guard let text, !text.isEmpty else { return nil }
        return text
    }
}
