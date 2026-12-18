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
    @ObservationIgnored private let signals: SearchSignals

    init(target: DetailTarget, feature: SearchFeature) {
        let detail = feature.servers.detail
        let source = target.source
        self.detail = detail
        self.source = source
        signals = feature.signals
        rows = feature.makeRowActions(searchID: target.searchID)
        resolution = HitResolution(target: target, feature: feature)
        content = Loader(
            signals: feature.signals, work: .refreshArtistContent, about: source.reference
        ) { () async throws(RequestFailure) -> ArtistContent in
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
            ?? Loader(signals: signals, work: .refreshArtistUnreleased, about: source.reference) {
                () async throws(RequestFailure) -> UnreleasedList in
                try await detail.artistUnreleased(of: source, artistName: name, matching: "")
            }
        if library == nil, let identityKey = hit.identityKey {
            let fetch: @Sendable () async throws(RequestFailure) -> LibraryTrackPage = {
                try await detail.libraryTracks(.artist(identityKey: identityKey))
            }
            library = Loader(
                signals: signals, work: .refreshArtistLibrary, about: identityKey, fetch)
        }
        async let released: Void = unreleased?.loadIfNeeded() ?? ()
        async let owned: Void = library?.loadIfNeeded() ?? ()
        _ = await (released, owned)
    }
}
