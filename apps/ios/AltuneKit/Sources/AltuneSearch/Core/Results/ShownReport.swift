package enum ShownReport {
    package static func due(
        on first: SearchPage?, hasHits: Bool, reported: SearchID?
    ) -> SearchID? {
        guard let searchID = first?.trackedID, hasHits, reported != searchID else { return nil }
        return searchID
    }

    package static func due(on first: SearchPage?, hits: [Hit], reported: SearchID?) -> SearchID? {
        due(on: first, hasHits: !hits.isEmpty, reported: reported)
    }
}
