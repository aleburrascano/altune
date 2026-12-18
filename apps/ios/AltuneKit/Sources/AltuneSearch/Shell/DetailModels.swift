import AltuneShared
import Observation

@MainActor
@Observable
public final class TrackDetailModel {
    public let rows: RowActions
    public let resolution: HitResolution
    public let related: Loader<HitList>
    public let enrichment: EnrichmentModel
    public let wrongAlbum: WrongAlbumModel

    @ObservationIgnored private let poll: AcquisitionPoll

    init(target: DetailTarget, feature: SearchFeature) {
        let detail = feature.servers.detail
        let source = target.source
        rows = feature.makeRowActions(searchID: target.searchID)
        resolution = HitResolution(target: target, feature: feature)
        related = Loader(signals: feature.signals, work: .refreshRelated, about: source.reference) {
            () async throws(RequestFailure) -> HitList in
            try await detail.relatedTracks(of: source)
        }
        enrichment = EnrichmentModel(detail: detail, signals: feature.signals)
        wrongAlbum = WrongAlbumModel(
            detail: detail, clock: feature.clock, eventID: feature.makeEventID())
        poll = AcquisitionPoll(clock: feature.clock)
        rows.onLibraryChange = { [weak self] in await self?.refresh() }
    }

    public var relatedView: ListView {
        related.state.listView
    }

    public func load() async {
        async let favorites: Void = rows.loadFavorites()
        await resolution.loadIfNeeded()
        if let hit = resolution.hit {
            async let extras: Void = enrichment.load(for: hit)
            await related.loadIfNeeded()
            await extras
        }
        await favorites
        followAcquisitions()
    }

    public func refresh() async {
        await resolution.load()
        await related.refresh()
        followAcquisitions()
    }

    public func stopPolling() {
        poll.stop()
    }

    package func waitForPollingToEnd() async {
        await poll.finished()
    }

    private func followAcquisitions() {
        poll.start(
            while: { [weak self] in self?.isAcquiring == true },
            refresh: { [weak self] in await self?.refresh() }
        )
    }

    private var isAcquiring: Bool {
        (resolution.hit.map { [$0] } ?? []).anyAcquiring
            || (related.value?.items ?? []).anyAcquiring
    }
}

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
        rows.onLibraryChange = { [weak self] in await self?.refresh() }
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

    public func refresh() async {
        await resolution.load()
        async let list: Void = tracks?.refresh() ?? ()
        async let owned: Void = library?.refresh() ?? ()
        _ = await (list, owned)
        followAcquisitions()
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
        library =
            library
            ?? Self.libraryLoader(identityKey: hit.identityKey, detail: detail, signals: signals)
        async let list: Void = loader.loadIfNeeded()
        async let owned: Void = library?.loadIfNeeded() ?? ()
        async let extras: Void = enrichment.load(for: hit)
        _ = await (list, owned, extras)
    }

    private static func libraryLoader(
        identityKey: String?,
        detail: any DetailServer,
        signals: SearchSignals
    ) -> Loader<LibraryTrackPage>? {
        guard let identityKey else { return nil }
        return Loader(signals: signals, work: .refreshAlbumLibrary, about: identityKey) {
            () async throws(RequestFailure) -> LibraryTrackPage in
            try await detail.libraryTracks(.album(identityKey: identityKey))
        }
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
