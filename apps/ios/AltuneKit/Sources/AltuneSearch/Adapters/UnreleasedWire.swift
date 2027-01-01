import AltuneAPI

extension WireMapping {
    static func unreleasedList(_ wire: Wire.UnreleasedPageResponse) -> UnreleasedList {
        UnreleasedList(
            items: wire.items.map(unreleased), count: wire.count,
            outcome: wire.pending ? .pending : .answered)
    }

    static func unreleased(_ wire: Wire.UnreleasedSongDTO) -> UnreleasedHit {
        UnreleasedHit(identityKey: IdentityKey(wire.identityKey), title: wire.title) {
            $0.artistName = nonEmpty(wire.artistName)
            $0.coverURL = webURL(wire.coverUrl)
            $0.releaseDate = nonEmpty(wire.releaseDate)
            $0.quality = nonEmpty(wire.quality)
            $0.versions = wire.versions.map(version)
            $0.openURL = webURL(wire.openUrl)
            $0.openHost = wire.openHost
            $0.offStreaming = wire.offStreaming
            $0.geniusURL = webURL(wire.geniusUrl)
            $0.bestVersionTitle = nonEmpty(wire.bestVersionTitle)
            $0.audioLinks = audioLinks(wire.audioLinks)
            $0.ownership = wire.owned.flatMap(ownership)
        }
    }

    static func version(_ wire: Wire.UnreleasedSongVersion) -> UnreleasedVersion {
        UnreleasedVersion(
            title: wire.title,
            label: nonEmpty(wire.label),
            quality: nonEmpty(wire.quality)
        )
    }
}
