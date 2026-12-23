import AltuneAPI
import Foundation

typealias Wire = Components.Schemas

enum WireMapping {
    static func page(_ wire: Wire.DiscoverySearchResponse) -> SearchPage {
        SearchPage(query: wire.query) {
            $0.offset = wire.offset
            $0.hasMore = wire.hasMore
            $0.isPartial = wire.partial
            $0.searchID = id(wire.searchId)
            $0.correctedQuery = nonEmpty(wire.correctedQuery)
            $0.originalQuery = nonEmpty(wire.originalQuery)
            $0.topResult = wire.topResult.map(hit)
            $0.sections = wire.sections.map(section)
            $0.results = wire.results.map(hit)
        }
    }

    static func section(_ wire: Wire.ResultSectionDTO) -> HitSection {
        HitSection(kind: kind(wire.kind), hasMore: wire.hasMore, items: wire.items.map(hit))
    }

    static func hit(_ wire: Wire.SearchResultDTO) -> Hit {
        let extras = wire.extras
        return Hit(kind: kind(wire.kind), title: wire.title) {
            $0.subtitle = nonEmpty(wire.subtitle)
            $0.imageURL = webURL(wire.imageUrl)
            $0.identityKey = id(wire.identityKey)
            $0.favoriteKey = id(wire.favoriteKey)
            $0.sources = wire.sources.compactMap(source)
            $0.year = extras.year
            $0.durationSeconds = extras.duration
            $0.explicit = extras.explicit
            $0.album = extras.album
            $0.isrc = extras.isrc.map(ISRC.init)
            $0.genre = extras.genre
            $0.mbid = extras.mbid.map(MBID.init)
            $0.trackNumber = extras.trackNumber
            $0.previewURL = webURL(extras.previewUrl)
            $0.featuredArtists = (extras.featuredArtists ?? []).map(\.name)
            $0.trackCount = extras.trackCount
            $0.recordType = recordType(extras.recordType)
            $0.ownership = ownership(extras)
            $0.ownedCount = extras.ownedCount
            $0.resultSignature = id(wire.resultSignature)
            $0.confidence = confidence(wire.confidence)
        }
    }

    static func audioLinks(_ wire: [Wire.AudioLinkDTO]) -> [HitSource] {
        wire.compactMap { link in
            guard let known = provider(link.provider), !link.externalId.isEmpty,
                !link.url.isEmpty
            else { return nil }
            return HitSource(provider: known, externalID: ExternalID(link.externalId))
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
        guard let known = provider(wire.provider), !wire.externalId.isEmpty else { return nil }
        return HitSource(provider: known, externalID: ExternalID(wire.externalId))
    }

    static func provider(_ wire: Wire.Provider) -> Provider? {
        wire == .unknown ? nil : Provider(wire.rawValue)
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
