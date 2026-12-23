import AltuneAPI

extension WireMapping {
    static func unreleasedList(_ wire: Wire.UnreleasedResponseDTO) -> UnreleasedList {
        UnreleasedList(
            items: wire.items.map { unreleased($0) }, outcome: wire.pending ? .pending : .answered)
    }

    static func unreleased(_ wire: Wire.UnreleasedItemDTO) -> UnreleasedHit {
        unreleased(wire, artistName: nil)
    }

    static func unreleased(_ wire: Wire.UnreleasedSearchItemDTO) -> UnreleasedHit {
        unreleased(wire, artistName: nonEmpty(wire.artist.name))
    }

    static func unreleased(
        _ wire: some UnreleasedWire, artistName: String?
    ) -> UnreleasedHit {
        UnreleasedHit(identityKey: IdentityKey(wire.identityKey), title: wire.title) {
            $0.artistName = artistName
            $0.coverURL = webURL(wire.coverUrl)
            $0.releaseDate = nonEmpty(wire.releaseDate)
            $0.quality = nonEmpty(wire.quality)
            $0.versions = (wire.versions ?? []).map(version)
            $0.openURL = webURL(wire.openUrl)
            $0.openHost = wire.openHost
            $0.offStreaming = wire.offStreaming
            $0.geniusURL = webURL(wire.geniusUrl)
            $0.bestVersionTitle = nonEmpty(wire.bestVersionTitle)
            $0.audioLinks = audioLinks(wire.audioLinks)
            $0.ownership = ownership(wire.extras)
        }
    }

    static func version(_ wire: Wire.UnreleasedVersionDTO) -> UnreleasedVersion {
        UnreleasedVersion(
            title: wire.title,
            label: nonEmpty(wire.label),
            quality: nonEmpty(wire.quality)
        )
    }
}

protocol UnreleasedWire {
    var identityKey: String { get }
    var title: String { get }
    var coverUrl: String? { get }
    var releaseDate: String? { get }
    var quality: String? { get }
    var versions: [Wire.UnreleasedVersionDTO]? { get }
    var openUrl: String? { get }
    var openHost: String? { get }
    var offStreaming: Bool { get }
    var geniusUrl: String? { get }
    var bestVersionTitle: String { get }
    var audioLinks: [Wire.AudioLinkDTO] { get }
    var extras: Wire.ExtrasDTO { get }
}

extension Wire.UnreleasedItemDTO: UnreleasedWire {}

extension Wire.UnreleasedSearchItemDTO: UnreleasedWire {}
