import AltuneShared
import Observation

@MainActor
@Observable
public final class ArtistDetailModel {
    public let rows: RowActions
    public let resolution: HitResolution
    public let content: Loader<ArtistContent>
    public private(set) var unreleased: Loader<UnreleasedList>?
    public private(set) var library: Loader<LibraryTrackPage>?

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let source: HitSource

    init(target: DetailTarget, feature: SearchFeature) {
        let detail = feature.servers.detail
        let source = target.source
        self.detail = detail
        self.source = source
        rows = feature.makeRowActions(searchID: target.searchID)
        resolution = HitResolution(target: target, search: feature.servers.search)
        content = Loader { () async throws(RequestFailure) -> ArtistContent in
            try await detail.artistContent(of: source)
        }
        rows.onLibraryChange = { [weak self] in await self?.refresh() }
    }

    public var topTracks: ListView {
        content.state.map(\.topTracks).listView
    }

    public var albums: ListView {
        content.state.map(\.albums).listView
    }

    public var releaseSections: [ReleaseSection] {
        albums.releaseSections
    }

    public var unreleasedRail: [UnreleasedRowValue] {
        (unreleased?.value?.items ?? []).prefix(UnreleasedQuery.railLimit).map(
            UnreleasedRowValue.init)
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

    public func refresh() async {
        await resolution.load()
        async let artist: Void = content.refresh()
        async let released: Void = unreleased?.refresh() ?? ()
        async let owned: Void = library?.refresh() ?? ()
        _ = await (artist, released, owned)
    }

    private func loadExtras(of hit: Hit) async {
        let detail = detail
        let source = source
        let name = hit.title
        unreleased =
            unreleased
            ?? Loader { () async throws(RequestFailure) -> UnreleasedList in
                try await detail.artistUnreleased(of: source, artistName: name, matching: "")
            }
        if library == nil, let identityKey = hit.identityKey {
            library = Loader { () async throws(RequestFailure) -> LibraryTrackPage in
                try await detail.libraryTracks(.artist(identityKey: identityKey))
            }
        }
        async let released: Void = unreleased?.loadIfNeeded() ?? ()
        async let owned: Void = library?.loadIfNeeded() ?? ()
        _ = await (released, owned)
    }
}
