import AltuneSearch

extension LibraryTracksView {
    var shownCount: String? {
        guard case .rows(let count, _) = self else { return nil }
        return count
    }

    var shownIDs: [TrackID]? {
        guard case .rows(_, let rows) = self else { return nil }
        return rows.map(\.id)
    }
}

extension UnreleasedResultsContent {
    var shownTitles: [String]? {
        guard case .rows(let hits) = self else { return nil }
        return hits.map(\.title)
    }
}
