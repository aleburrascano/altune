import AltuneAPI

extension WireMapping {
    static func unreleasedList(_ wire: Wire.UnreleasedResponseDTO) -> UnreleasedList {
        UnreleasedList(
            items: wire.items.map { unreleased($0) }, outcome: wire.pending ? .pending : .answered)
    }

    static func unreleased(_ wire: Wire.UnreleasedItemDTO) -> UnreleasedHit {
        unreleased(UnreleasedWire(wire), artistName: nil)
    }

    static func unreleased(_ wire: Wire.UnreleasedSearchItemDTO) -> UnreleasedHit {
        unreleased(UnreleasedWire(wire), artistName: nonEmpty(wire.artist.name))
    }

    static func unreleased(_ wire: UnreleasedWire, artistName: String?) -> UnreleasedHit {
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

struct UnreleasedWire {
    let identityKey: String
    let title: String
    let coverUrl: String?
    let releaseDate: String?
    let quality: String?
    let versions: [Wire.UnreleasedVersionDTO]?
    let openUrl: String?
    let openHost: String?
    let offStreaming: Bool
    let geniusUrl: String?
    let bestVersionTitle: String
    let audioLinks: [Wire.AudioLinkDTO]
    let extras: Wire.ExtrasDTO

    init(_ wire: Wire.UnreleasedItemDTO) {
        identityKey = wire.identityKey
        title = wire.title
        coverUrl = wire.coverUrl
        releaseDate = wire.releaseDate
        quality = wire.quality
        versions = wire.versions
        openUrl = wire.openUrl
        openHost = wire.openHost
        offStreaming = wire.offStreaming
        geniusUrl = wire.geniusUrl
        bestVersionTitle = wire.bestVersionTitle
        audioLinks = wire.audioLinks
        extras = wire.extras
    }

    init(_ wire: Wire.UnreleasedSearchItemDTO) {
        identityKey = wire.identityKey
        title = wire.title
        coverUrl = wire.coverUrl
        releaseDate = wire.releaseDate
        quality = wire.quality
        versions = wire.versions
        openUrl = wire.openUrl
        openHost = wire.openHost
        offStreaming = wire.offStreaming
        geniusUrl = wire.geniusUrl
        bestVersionTitle = wire.bestVersionTitle
        audioLinks = wire.audioLinks
        extras = wire.extras
    }
}
