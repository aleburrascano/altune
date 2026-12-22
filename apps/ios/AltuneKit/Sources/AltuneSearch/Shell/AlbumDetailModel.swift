import AltuneShared
import Observation

@MainActor
@Observable
public final class AlbumDetailModel {
    @ObservationIgnored public private(set) lazy var rows: RowActions = RowActions(
        feature: feature,
        list: RowList(
            originID: { [searchID = resolution.target.searchID] in searchID },
            isShown: { true },
            readAfterChange: { [weak self] _ in await self?.refresh() }))
    public let resolution: HitResolution
    public private(set) var tracks: Loader<HitList>?
    public private(set) var library: Loader<LibraryTrackPage>?
    public let enrichment: EnrichmentModel
    @ObservationIgnored public private(set) lazy var saver: AlbumSaver = AlbumSaver(
        library: feature.servers.library, rows: rows, signals: feature.signals)
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let readClock: ReadClock
    @ObservationIgnored private let poll: AcquisitionPoll
    @ObservationIgnored private let feature: SearchFeature

    init(target: DetailTarget, feature: SearchFeature) {
        detail = feature.servers.detail
        signals = feature.signals
        readClock = feature.readClock
        self.feature = feature
        resolution = HitResolution(target: target, feature: feature)
        poll = AcquisitionPoll(clock: feature.clock)
        enrichment = EnrichmentModel(
            detail: feature.servers.detail, signals: feature.signals, readClock: feature.readClock)
        resolution.onFound = { [rows] hit, asked in rows.rowsRead([hit], asked: asked) }
        saver.onFinished = { [weak self] in await self?.refresh() }
    }

    package var unsavedTracks: [Hit] {
        SaveAll.offered(tracks?.value?.items ?? [], isSaving: rows.isSaving)
    }

    public func saveAll() async {
        guard let album = resolution.hit else { return }
        await saver.saveAll(unsavedTracks, from: album)
    }

    public var buttons: AlbumButtons {
        AlbumButtons(
            playable: playable.count, unsaved: unsavedTracks.count, isSaving: saver.isSaving)
    }

    package var playable: [PlayTrack] {
        (tracks?.value?.items ?? []).playableTracks
    }

    public var tracksView: ListView {
        tracks?.state.listView ?? .loading
    }

    public func load() async {
        async let favorites: Void = rows.loadFavorites()
        await resolution.loadIfNeeded()
        if let hit = resolution.hit { await loadContent(of: hit) }
        await favorites
        followAcquisitions()
    }

    public func retryLoad() async {
        await resolution.retry()
        await load()
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        let found = await resolution.load()
        async let list = tracks?.refresh()
        async let owned = library?.refresh()
        let listed = await list
        let owns = await owned
        let failure = FailureMessage.chosen([found, listed.flatMap(\.self), owns.flatMap(\.self)])
        refreshFailure = FailureMessage.refresh(after: failure, shown: refreshFailure)
        followAcquisitions()
        return failure
    }

    public func playAll() {
        rows.play(playable)
    }

    public func stopPolling() {
        poll.stop()
    }

    package func waitForPollingToEnd() async {
        await poll.finished()
    }

    private func loadContent(of hit: Hit) async {
        let detail = detail
        let source = resolution.target.source
        let hint = AlbumHint(title: hit.title, artist: hit.subtitle)
        if tracks == nil {
            let loader = Loader.tracks(
                of: source, hint: hint, from: detail, signals: signals, readClock: readClock)
            loader.onRead = { [rows] list, asked in rows.rowsRead(list.items, asked: asked) }
            tracks = loader
        }
        if library == nil, let identityKey = hit.identityKey {
            library = .libraryTracks(
                .album(identityKey: identityKey), from: detail, signals: signals,
                readClock: readClock)
        }
        async let list: Void = tracks?.loadIfNeeded() ?? ()
        async let owned: Void = library?.loadIfNeeded() ?? ()
        async let extras: Void = enrichment.load(for: hit)
        _ = await (list, owned, extras)
    }

    private func followAcquisitions() {
        poll.start(
            while: { [weak self] in self?.isAcquiring == true },
            refresh: { [weak self] in await self?.refresh() }
        )
    }

    private var isAcquiring: Bool {
        DetailPolling.keepsPolling(hit: resolution.hit, rows: tracks?.value?.items)
    }
}
