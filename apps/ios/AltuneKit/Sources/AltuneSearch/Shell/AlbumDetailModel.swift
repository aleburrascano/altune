import AltuneShared
import AltuneStrings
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
        rows.onLibraryChange = { [weak self] _ in
            guard let self else { return nil }
            return await refresh()
        }
        saver.onFinished = { [weak self] in await self?.refresh() }
    }

    public var unsavedTracks: [Hit] {
        SaveAll.unsaved(tracks?.value?.items ?? [])
    }

    public func saveAll() async {
        guard let album = resolution.hit else { return }
        let notInFlight = (tracks?.value?.items ?? []).filter { !rows.isSaving($0) }
        await saver.saveAll(notInFlight, from: album)
    }

    public var playTitle: String {
        playable.isEmpty
            ? Strings.Library.Track.Play.action
            : Strings.Search.Album.PlayAll.action(count: playable.count)
    }

    public var saveAllTitle: String {
        saver.isSaving
            ? Strings.Search.Save.Saving.status
            : Strings.Search.Album.SaveAll.action(count: unsavedTracks.count)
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
        await resolution.load()
        async let list = tracks?.refresh()
        async let owned = library?.refresh()
        let failures = await [list, owned].map { $0.flatMap { $0 } }
        let failure = failures.compactMap { $0 }.first
        if failure == nil { rows.listReadAgain() }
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
        (resolution.hit.map { [$0] } ?? []).anyAcquiring
            || (tracks?.value?.items ?? []).anyAcquiring
    }
}
