import AltuneAPI
import Foundation

typealias Wire = Components.Schemas

enum WireMapping {
    static func hit(_ wire: Wire.SearchResultDTO) -> Hit {
        let extras = wire.extras
        return Hit(
            kind: kind(wire.kind),
            title: wire.title,
            subtitle: nonEmpty(wire.subtitle),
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
            confidence: confidence(wire.confidence)
        )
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
