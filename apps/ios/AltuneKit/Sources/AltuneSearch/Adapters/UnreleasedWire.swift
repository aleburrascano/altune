import AltuneAPI

extension WireMapping {
    static func unreleasedList(_ wire: Wire.UnreleasedResponseDTO) -> UnreleasedList {
        UnreleasedList(items: wire.items.map { unreleased($0) }, isPending: wire.pending)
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
        UnreleasedHit(
            identityKey: IdentityKey(wire.identityKey),
            title: wire.title,
            artistName: artistName,
            coverURL: webURL(wire.coverUrl),
            releaseDate: nonEmpty(wire.releaseDate),
            quality: nonEmpty(wire.quality),
            versions: (wire.versions ?? []).map(version),
            openURL: webURL(wire.openUrl),
            openHost: wire.openHost,
            offStreaming: wire.offStreaming,
            geniusURL: webURL(wire.geniusUrl),
            bestVersionTitle: nonEmpty(wire.bestVersionTitle),
            audioLinks: audioLinks(wire.audioLinks),
            ownership: ownership(wire.extras)
        )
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
