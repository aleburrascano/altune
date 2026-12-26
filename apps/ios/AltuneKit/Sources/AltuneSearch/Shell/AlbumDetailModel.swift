import AltuneShared
import Observation

@MainActor
@Observable
public final class AlbumDetailModel: DetailPageModel {
    public let rows: RowActions
    public let resolution: HitResolution
    public let library: LibrarySection
    public let saver: AlbumSaver
    public private(set) var refreshFailure: String?

    @ObservationIgnored private let frame: DetailFrame

    init(frame: DetailFrame, detail: DetailAccess, library: any LibraryServer) {
        self.frame = frame
        rows = frame.rows
        resolution = frame.resolution
        self.library = LibrarySection(detail: detail)
        saver = AlbumSaver(
            send: AlbumSend(library: library, signals: detail.setup.signals), rows: frame.rows)
        frame.serve(self)
    }

    private var tracks: [Hit] {
        resolution.listed
    }

    private var unsavedTracks: [Hit] {
        SaveAll.offered(tracks, isSaving: rows.isSaving)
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
        tracks.playableTracks
    }

    public var tracksView: ListView {
        ListView.album(resolution.phase, tracks: tracks)
    }

    public func load() async {
        async let favorites: Void = rows.loadFavorites()
        await resolution.loadIfNeeded()
        if let hit = resolution.hit {
            await library.load(hit.identityKey.map(LibraryFilter.album))
        }
        await favorites
        followAcquisitions()
    }

    @discardableResult
    public func refresh() async -> RequestFailure? {
        let found = await resolution.load()
        let owns = await library.refresh()
        let failure = FailureMessage.chosen([found, owns])
        refreshFailure = FailureMessage.refresh(after: failure, shown: refreshFailure)
        followAcquisitions()
        return failure
    }

    public func playAll() {
        rows.play(playable)
    }

    public func stopPolling() {
        frame.poll.stop()
    }

    package func waitForPollingToEnd() async {
        await frame.poll.finished()
    }

    private func followAcquisitions() {
        frame.start(following: { [weak self] in self?.tracks })
    }
}
