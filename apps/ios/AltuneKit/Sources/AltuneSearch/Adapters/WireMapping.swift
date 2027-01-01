import AltuneAPI
import Foundation

typealias Wire = Components.Schemas

enum WireMapping {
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

    static func id<Kind>(_ text: String?) -> Identifier<Kind>? {
        nonEmpty(text).map(Identifier.init)
    }

    static func nonEmpty(_ text: String?) -> String? {
        guard let text, !text.isEmpty else { return nil }
        return text
    }
}
