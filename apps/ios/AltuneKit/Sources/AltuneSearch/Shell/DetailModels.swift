import AltuneShared
import Observation

@MainActor
@Observable
public final class TrackDetailModel {
    public let rows: RowActions
    public let resolution: HitResolution
    public let related: Loader<HitList>

    @ObservationIgnored private let poll: AcquisitionPoll

    init(target: DetailTarget, feature: SearchFeature) {
        let detail = feature.servers.detail
        let source = target.source
        rows = feature.makeRowActions()
        resolution = HitResolution(target: target, search: feature.servers.search)
        related = Loader { () async throws(RequestFailure) -> HitList in
            try await detail.relatedTracks(of: source)
        }
        poll = AcquisitionPoll(clock: feature.clock)
        rows.onLibraryChange = { [weak self] in await self?.refresh() }
    }

    public var relatedView: ListView {
        related.state.listView
    }

    public func load() async {
        async let favorites: Void = rows.loadFavorites()
        await resolution.loadIfNeeded()
        if resolution.hit != nil { await related.loadIfNeeded() }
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

    public func waitForPollingToEnd() async {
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

    @ObservationIgnored private let detail: any DetailServer
    @ObservationIgnored private let poll: AcquisitionPoll

    init(target: DetailTarget, feature: SearchFeature) {
        detail = feature.servers.detail
        rows = feature.makeRowActions()
        resolution = HitResolution(target: target, search: feature.servers.search)
        poll = AcquisitionPoll(clock: feature.clock)
        rows.onLibraryChange = { [weak self] in await self?.refresh() }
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

    public func waitForPollingToEnd() async {
        await poll.finished()
    }

    private func loadContent(of hit: Hit) async {
        let detail = detail
        let source = resolution.target.source
        let hint = AlbumHint(title: hit.title, artist: hit.subtitle)
        let loader =
            tracks
            ?? Loader { () async throws(RequestFailure) -> HitList in
                try await detail.albumTracks(of: source, hint: hint)
            }
        tracks = loader
        library = library ?? Self.libraryLoader(identityKey: hit.identityKey, detail: detail)
        async let list: Void = loader.loadIfNeeded()
        async let owned: Void = library?.loadIfNeeded() ?? ()
        _ = await (list, owned)
    }

    private static func libraryLoader(
        identityKey: String?,
        detail: any DetailServer
    ) -> Loader<LibraryTrackPage>? {
        guard let identityKey else { return nil }
        return Loader { () async throws(RequestFailure) -> LibraryTrackPage in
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
