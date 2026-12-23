import AltuneShared
import Observation

@MainActor
@Observable
public final class ArtistDetailModel {
    @ObservationIgnored public private(set) lazy var rows: RowActions = RowActions(
        feature: feature,
        list: RowList(
            originID: { [searchID = target.searchID] in searchID },
            isShown: { true },
            readAfterChange: { [weak self] _ in await self?.refresh() }))
    @ObservationIgnored public private(set) lazy var resolution: HitResolution = HitResolution(
        target: target, feature: feature, onFound: rows.rowsRead)
    @ObservationIgnored private lazy var content: Loader<ArtistContent> = Loader(
        signals: signals, readCounter: readCounter, work: .refreshArtistContent,
        about: source.reference, onRead: rows.rowsRead
    ) { [detail, source] (_: ArtistContent?) async throws(RequestFailure) -> ArtistContent in
        try await detail.artistContent(of: source)
    }
    private var unreleased: Loader<UnreleasedList>?
    public private(set) var library: LibraryTracks?
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let source: HitSource
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let readCounter: ReadCounter
    @ObservationIgnored private let feature: SearchFeature
    @ObservationIgnored private let target: DetailTarget

    init(target: DetailTarget, feature: SearchFeature) {
        let detail = feature.servers.detail
        let source = target.source
        self.detail = detail
        self.source = source
        signals = feature.signals
        readCounter = feature.readCounter
        self.feature = feature
        self.target = target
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

    public func retryLoad() async {
        await resolution.retry()
        await load()
    }

    public func retryContent() async {
        await content.load()
    }

    public func retryUnreleased() async {
        await unreleased?.load()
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
            unreleased = Loader(
                signals: signals, readCounter: readCounter, work: .refreshArtistUnreleased,
                about: source.reference, onRead: rows.rowsRead
            ) { (_: UnreleasedList?) async throws(RequestFailure) -> UnreleasedList in
                try await detail.artistUnreleased(of: source, artistName: name, matching: "")
            }
        }
        if library == nil, let identityKey = hit.identityKey {
            library = LibraryTracks(
                .artist(identityKey: identityKey), from: detail, signals: signals,
                readCounter: readCounter)
        }
        async let released: Void = unreleased?.loadIfNeeded() ?? ()
        async let owned: Void = library?.loadIfNeeded() ?? ()
        _ = await (released, owned)
    }
}
