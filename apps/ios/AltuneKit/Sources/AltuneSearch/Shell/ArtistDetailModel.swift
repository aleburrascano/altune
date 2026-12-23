import AltuneShared
import Observation

@MainActor
@Observable
public final class ArtistDetailModel: DetailPageModel {
    public let rows: RowActions
    public let resolution: HitResolution
    public let content: Loader<ArtistContent>
    public private(set) var unreleased: Loader<UnreleasedList>?
    public let library: LibrarySection
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let frame: DetailFrame
    @ObservationIgnored private let detail: DetailAccess

    init(frame: DetailFrame, detail: DetailAccess) {
        self.frame = frame
        rows = frame.rows
        resolution = frame.resolution
        self.detail = detail
        library = LibrarySection(detail: detail)
        let server = detail.detail
        let source = frame.source
        content = Loader(
            detail.setup,
            report: ReadReport(
                .refreshArtistContent, about: .source(source), onRead: frame.rows.rowsRead),
            fetch: Fetch { (_: ArtistContent?) async throws(RequestFailure) -> ArtistContent in
                try await server.artistContent(of: source)
            })
        frame.serve(self)
    }

    public var topTracks: ListView {
        content.state.map(\.topTracks).listView
    }

    private var albums: ListView {
        content.state.map(\.albums).listView
    }

    public var releaseSections: [ReleaseSection] {
        albums.releaseSections
    }

    public var unreleasedRail: [UnreleasedRowValue] {
        UnreleasedQuery.rail(unreleased?.value?.items ?? []).map(rows.unreleasedRow)
    }

    public var unreleasedRailState: UnreleasedRail {
        unreleased?.state.rail ?? .hidden
    }

    public var unreleasedTotal: Int {
        unreleased?.value?.items.count ?? 0
    }

    public func load() async {
        async let favorites: Void = rows.loadFavorites()
        async let artist: Void = content.loadIfNeeded()
        await resolution.loadIfNeeded()
        if let hit = resolution.hit { await loadExtras(of: hit) }
        _ = await (favorites, artist)
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        let found = await resolution.load()
        async let artist = content.refresh()
        async let released = unreleased?.refresh()
        async let owned = library.refresh()
        let unreleasedFailure = await released
        let owns = await owned
        let failure = FailureMessage.chosen([
            found, await artist, unreleasedFailure.flatMap(\.self), owns,
        ])
        refreshFailure = FailureMessage.refresh(after: failure, shown: refreshFailure)
        return failure
    }

    private func loadExtras(of hit: Hit) async {
        if unreleased == nil {
            unreleased = unreleasedLoader(name: hit.title)
        }
        async let released: Void = unreleased?.loadIfNeeded() ?? ()
        async let owned: Void = library.load(hit.identityKey.map(LibraryFilter.artist))
        _ = await (released, owned)
    }

    private func unreleasedLoader(name: String) -> Loader<UnreleasedList> {
        let server = detail.detail
        let source = frame.source
        return Loader(
            detail.setup,
            report: ReadReport(
                .refreshArtistUnreleased, about: .source(source), onRead: rows.rowsRead),
            fetch: Fetch { (_: UnreleasedList?) async throws(RequestFailure) -> UnreleasedList in
                try await server.artistUnreleased(of: source, artistName: name, matching: "")
            })
    }
}
