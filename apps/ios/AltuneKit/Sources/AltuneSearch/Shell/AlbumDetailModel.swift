import AltuneShared
import Observation

@MainActor
@Observable
public final class AlbumDetailModel: DetailPageModel {
    public let rows: RowActions
    public let resolution: HitResolution
    public private(set) var tracks: Loader<HitList>?
    public let library: LibrarySection
    public let enrichment: EnrichmentModel
    public let saver: AlbumSaver
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let frame: DetailFrame
    @ObservationIgnored private let detail: DetailAccess

    init(frame: DetailFrame, detail: DetailAccess, library: any LibraryServer) {
        self.frame = frame
        rows = frame.rows
        resolution = frame.resolution
        self.detail = detail
        self.library = LibrarySection(detail: detail)
        enrichment = EnrichmentModel(detail: detail)
        saver = AlbumSaver(
            send: AlbumSend(library: library, signals: detail.setup.signals), rows: frame.rows)
        frame.serve(self)
    }

    private var unsavedTracks: [Hit] {
        SaveAll.offered(tracks?.value?.items ?? [], isSaving: rows.isSaving)
    }

    public func saveAll() async {
        guard let album = resolution.hit else { return }
        await saver.saveAll(unsavedTracks, from: album) { [weak self] in await self?.refresh() }
    }

    public var buttons: AlbumButtons {
        AlbumButtons(
            playable: playable.count, unsaved: unsavedTracks.count, isSaving: saver.isSaving)
    }

    private var playable: [PlayTrack] {
        (tracks?.value?.items ?? []).playableTracks
    }

    public var tracksView: ListView {
        tracks?.view ?? .loading
    }

    public func load() async {
        async let favorites: Void = rows.loadFavorites()
        await resolution.loadIfNeeded()
        if let hit = resolution.hit { await loadContent(of: hit) }
        await favorites
        followAcquisitions()
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        let found = await resolution.load()
        async let list = tracks?.refresh()
        async let owned = library.refresh()
        let listed = await list
        let owns = await owned
        let failure = FailureMessage.chosen([found, listed.flatMap(\.self), owns])
        refreshFailure = FailureMessage.refresh(after: failure, shown: refreshFailure)
        followAcquisitions()
        return failure
    }

    public func playAll() {
        rows.play(playable)
    }

    private func loadContent(of hit: Hit) async {
        let hint = AlbumHint(title: hit.title, artist: hit.subtitle)
        if tracks == nil {
            tracks = tracksLoader(hint: hint)
        }
        async let list: Void = tracks?.loadIfNeeded() ?? ()
        async let owned: Void = library.load(hit.identityKey.map(LibraryFilter.album))
        async let extras: Void = enrichment.load(for: hit)
        _ = await (list, owned, extras)
    }

    private func tracksLoader(hint: AlbumHint) -> Loader<HitList> {
        let server = detail.detail
        let source = frame.source
        return Loader(
            detail.setup,
            report: ReadReport(.refreshAlbumTracks, about: .source(source), onRead: rows.rowsRead),
            fetch: Fetch { (_: HitList?) async throws(RequestFailure) -> HitList in
                try await server.albumTracks(of: source, hint: hint)
            })
    }

    public func stopPolling() {
        frame.poll.stop()
    }

    package func waitForPollingToEnd() async {
        await frame.poll.finished()
    }

    private func followAcquisitions() {
        frame.start(while: { [weak self] in self?.isAcquiring == true })
    }

    private var isAcquiring: Bool {
        DetailPolling.keepsPolling(hit: resolution.hit, rows: tracks?.value?.items)
    }
}
