import AltuneShared
import Observation

@MainActor
@Observable
public final class ArtistDetailModel {
    @ObservationIgnored public private(set) lazy var rows: RowActions = RowActions(
        feature: feature,
        list: RowList(
            originID: { [searchID = resolution.target.searchID] in searchID },
            isShown: { true },
            readAfterChange: { [weak self] _ in await self?.refresh() }))
    public let resolution: HitResolution
    public let content: Loader<ArtistContent>
    public private(set) var unreleased: Loader<UnreleasedList>?
    public private(set) var library: Loader<LibraryTrackPage>?
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let source: HitSource
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let readClock: ReadClock
    @ObservationIgnored private let feature: SearchFeature

    init(target: DetailTarget, feature: SearchFeature) {
        let detail = feature.servers.detail
        let source = target.source
        self.detail = detail
        self.source = source
        signals = feature.signals
        readClock = feature.readClock
        self.feature = feature
        resolution = HitResolution(target: target, feature: feature)
        content = Loader(
            signals: feature.signals, readClock: feature.readClock, work: .refreshArtistContent,
            about: source.reference
        ) { (_: ArtistContent?) async throws(RequestFailure) -> ArtistContent in
            try await detail.artistContent(of: source)
        }
        resolution.onFound = { [rows] hit, asked in rows.rowsRead([hit], asked: asked) }
        content.onRead = { [rows] found, asked in rows.rowsRead(found.hits, asked: asked) }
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
                signals: signals, readClock: readClock, work: .refreshArtistUnreleased,
                about: source.reference
            ) { (_: UnreleasedList?) async throws(RequestFailure) -> UnreleasedList in
                try await detail.artistUnreleased(of: source, artistName: name, matching: "")
            }
            loader.onRead = { [rows] list, asked in
                rows.rowsRead(unreleased: list.items, asked: asked)
            }
            unreleased = loader
        }
        if library == nil, let identityKey = hit.identityKey {
            library = .libraryTracks(
                .artist(identityKey: identityKey), from: detail, signals: signals,
                readClock: readClock)
        }
        async let released: Void = unreleased?.loadIfNeeded() ?? ()
        async let owned: Void = library?.loadIfNeeded() ?? ()
        _ = await (released, owned)
    }
}
