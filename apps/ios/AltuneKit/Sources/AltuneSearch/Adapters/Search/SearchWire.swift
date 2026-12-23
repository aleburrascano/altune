import AltuneAPI

extension WireMapping {
    static func page(_ wire: Wire.DiscoverySearchResponse) -> SearchPage {
        SearchPage(
            query: wire.query,
            offset: wire.offset,
            hasMore: wire.hasMore,
            isPartial: wire.partial,
            searchID: id(wire.searchId),
            correctedQuery: nonEmpty(wire.correctedQuery),
            originalQuery: nonEmpty(wire.originalQuery),
            topResult: wire.topResult.map(hit),
            sections: wire.sections.map(section),
            results: wire.results.map(hit)
        )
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
