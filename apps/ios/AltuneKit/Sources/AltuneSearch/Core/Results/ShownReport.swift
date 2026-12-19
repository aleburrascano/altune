package enum ShownReport {
    package static func due(
        on first: SearchPage?, hasHits: Bool, reported: SearchID?
    ) -> SearchID? {
        guard let searchID = first?.trackedID, hasHits, reported != searchID else { return nil }
        return searchID
    }
}
