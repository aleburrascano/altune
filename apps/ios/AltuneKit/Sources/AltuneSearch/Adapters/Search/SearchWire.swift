import AltuneAPI

extension WireMapping {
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
