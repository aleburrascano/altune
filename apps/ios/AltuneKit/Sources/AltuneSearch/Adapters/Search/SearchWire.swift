import AltuneAPI

extension WireMapping {
    static func found(_ wire: Wire.FindResponse, kinds: [HitKind]) -> SearchPage {
        SearchPage.found(
            query: wire.query,
            searchID: id(wire.searchId),
            top: wire.topResult.map(found),
            sections: wire.sections.map(foundSection),
            kinds: kinds)
    }

    static func foundSection(_ wire: Wire.FindSectionDTO) -> HitSection {
        HitSection(kind: kind(wire.kind), hasMore: wire.hasMore, items: wire.items.map(found))
    }

    static func found(_ wire: Wire.FoundItemDTO) -> Hit {
        Hit(kind: kind(wire.kind), title: wire.title) {
            $0.subtitle = nonEmpty(wire.artists.joined(separator: ", "))
            $0.imageURL = webURL(wire.imageUrl)
            $0.identityKey = id(wire.identityKey)
            $0.favoriteKey = id(wire.favoriteKey)
            $0.sources = wire.sources.compactMap(source)
            $0.year = wire.year
            $0.durationSeconds = wire.durationSeconds
            $0.explicit = wire.explicit
            $0.album = nonEmpty(wire.album)
            $0.ownership = wire.owned.flatMap(ownership)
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
}
