import AltuneSearch

extension LibraryTracksView {
    var shownCount: String? {
        guard case .rows(let count, _, _) = self else { return nil }
        return count
    }

    var shownIDs: [TrackID]? {
        guard case .rows(_, let rows, _) = self else { return nil }
        return rows.map(\.id)
    }

    var shownEnd: LibraryListEnd? {
        guard case .rows(_, _, let end) = self else { return nil }
        return end
    }
}

extension UnreleasedResultsContent {
    var shownTitles: [String]? {
        guard case .rows(let hits) = self else { return nil }
        return hits.map(\.title)
    }
}
