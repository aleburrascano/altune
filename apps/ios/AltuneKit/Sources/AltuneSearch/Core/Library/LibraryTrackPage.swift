public struct LibraryTrackPage: Equatable, Sendable {
    static let pageSize = 100
    static let maximumShown = 2000

    package let items: [LibraryTrack]
    package let total: Int

    package init(items: [LibraryTrack], total: Int) {
        self.items = items
        self.total = total
    }

    package var hasMore: Bool {
        items.count < min(total, Self.maximumShown)
    }

    package var nextPage: LibraryPageRequest? {
        guard hasMore else { return nil }
        let limit = min(Self.pageSize, Self.maximumShown - items.count)
        return LibraryPageRequest(offset: items.count, limit: limit)
    }

    package func adding(_ next: LibraryTrackPage) -> LibraryTrackPage {
        LibraryTrackPage(items: items + next.items, total: next.total)
    }
}

package struct LibraryPageRequest: Equatable, Sendable {
    package let offset: Int
    package let limit: Int

    package init(offset: Int, limit: Int) {
        self.offset = offset
        self.limit = limit
    }

    package static func rereading(_ shown: LibraryTrackPage?) -> LibraryPageRequest {
        let count = shown?.items.count ?? 0
        return LibraryPageRequest(
            offset: 0,
            limit: min(LibraryTrackPage.maximumShown, max(LibraryTrackPage.pageSize, count)))
    }
}
