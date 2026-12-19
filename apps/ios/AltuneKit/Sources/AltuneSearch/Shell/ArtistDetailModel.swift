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
    public private(set) var refreshFailure: String?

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
        resolution.onAsk = { [rows] in rows.rowsAsked() }
        content.onAsk = { [rows] in
            let shown = rows.rowsAsked()
            return { found in shown(found.hits) }
        }
        rows.onLibraryChange = { [weak self] _ in
            guard let self else { return nil }
            return await refresh()
        }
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

    public func retryLoad() async {
        await resolution.retry()
        await load()
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        let found = await resolution.load()
        async let artist = content.refresh()
        async let released = unreleased?.refresh()
        async let owned = library?.refresh()
        let unreleasedFailure = await released
        let owns = await owned
        let failure = FailureMessage.chosen([
            found, await artist, unreleasedFailure.flatMap(\.self), owns.flatMap(\.self),
        ])
        refreshFailure = FailureMessage.refresh(after: failure, shown: refreshFailure)
        return failure
    }

    private func loadExtras(of hit: Hit) async {
        let detail = detail
        let source = source
        let name = hit.title
        if unreleased == nil {
            let loader = Loader(
                signals: signals, work: .refreshArtistUnreleased, about: source.reference
            ) { () async throws(RequestFailure) -> UnreleasedList in
                try await detail.artistUnreleased(of: source, artistName: name, matching: "")
            }
            loader.onAsk = { [rows] in
                let shown = rows.unreleasedRowsAsked()
                return { list in shown(list.items) }
            }
            unreleased = loader
        }
        if library == nil, let identityKey = hit.identityKey {
            library = .libraryTracks(
                .artist(identityKey: identityKey), from: detail, signals: signals)
        }
        async let released: Void = unreleased?.loadIfNeeded() ?? ()
        async let owned: Void = library?.loadIfNeeded() ?? ()
        _ = await (released, owned)
    }
}
