import AltuneAPI
import Foundation

typealias Wire = Components.Schemas

enum WireMapping {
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

    static func source(_ wire: Wire.ProviderLink) -> HitSource? {
        guard let known = provider(wire.provider), !wire.externalId.isEmpty else { return nil }
        return HitSource(provider: known, externalID: ExternalID(wire.externalId))
    }

    static func ownership(_ wire: Wire.OwnedTrackDTO) -> Ownership? {
        guard let trackID: TrackID = id(wire.trackId) else { return nil }
        return Ownership(trackID: trackID, status: status(wire.status))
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

    static func id<Kind>(_ text: String?) -> Identifier<Kind>? {
        nonEmpty(text).map(Identifier.init)
    }

    static func nonEmpty(_ text: String?) -> String? {
        guard let text, !text.isEmpty else { return nil }
        return text
    }
}
