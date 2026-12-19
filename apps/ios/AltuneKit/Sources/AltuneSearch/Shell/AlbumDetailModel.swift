import AltuneShared
import Observation

@MainActor
@Observable
public final class AlbumDetailModel {
    public let rows: RowActions
    public let resolution: HitResolution
    public private(set) var tracks: Loader<HitList>?
    public private(set) var library: Loader<LibraryTrackPage>?
    public let enrichment: EnrichmentModel
    public let saver: AlbumSaver
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let signals: SearchSignals
    @ObservationIgnored private let poll: AcquisitionPoll

    init(target: DetailTarget, feature: SearchFeature) {
        detail = feature.servers.detail
        signals = feature.signals
        rows = feature.makeRowActions(searchID: target.searchID)
        resolution = HitResolution(target: target, feature: feature)
        poll = AcquisitionPoll(clock: feature.clock)
        enrichment = EnrichmentModel(detail: feature.servers.detail, signals: feature.signals)
        saver = AlbumSaver(library: feature.servers.library, signals: feature.signals)
        resolution.onAsk = { [rows] in rows.rowsAsked() }
        rows.onLibraryChange = { [weak self] _ in
            guard let self else { return nil }
            return await refresh()
        }
        saver.onFinished = { [weak self] in await self?.refresh() }
        saver.onAdded = { [rows] hits in rows.guardAdded(hits) }
    }

    public var unsavedTracks: [Hit] {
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

    public var playable: [PlayTrack] {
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
        let failures = await [found] + [list, owned].map { $0.flatMap { $0 } }
        let failure = FailureMessage.chosen(failures)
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
        let loader =
            tracks
            ?? Loader(signals: signals, work: .refreshAlbumTracks, about: source.reference) {
                () async throws(RequestFailure) -> HitList in
                try await detail.albumTracks(of: source, hint: hint)
            }
        loader.onAsk = { [rows] in
            let shown = rows.rowsAsked()
            return { list in shown(list.items) }
        }
        tracks = loader
        if library == nil, let identityKey = hit.identityKey {
            library = .libraryTracks(
                .album(identityKey: identityKey), from: detail, signals: signals)
        }
        async let list: Void = loader.loadIfNeeded()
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
