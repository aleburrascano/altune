import AltuneShared
import Observation

@MainActor
@Observable
public final class LibrarySection {
    public private(set) var tracks: LibraryTracks?

    @ObservationIgnored private let detail: DetailAccess

    init(detail: DetailAccess) {
        self.detail = detail
    }

    func load(_ filter: LibraryFilter?) async {
        if tracks == nil {
            tracks = LibraryTracks.section(filter, from: detail)
        }
        await tracks?.loadIfNeeded()
    }

    func refresh() async -> RequestFailure? {
        guard let tracks else { return nil }
        return await tracks.refresh()
    }
}
