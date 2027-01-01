import AltuneShared
import Foundation

public struct SearchDevice: Sendable {
    let playback: any PlaybackPort
    let downloads: any DownloadsPort
    let clock: any WallClock

    public init(
        playback: any PlaybackPort, downloads: any DownloadsPort, clock: any WallClock
    ) {
        self.playback = playback
        self.downloads = downloads
        self.clock = clock
    }
}

public struct SearchReporting: Sendable {
    let signals: SearchSignals
    let makeEventID: @Sendable () -> EventID

    public init(
        signals: SearchSignals = .silent,
        makeEventID: @escaping @Sendable () -> EventID = { EventID(UUID()) }
    ) {
        self.signals = signals
        self.makeEventID = makeEventID
    }
}

public struct SearchFeature: Sendable {
    private let servers: SearchServers
    private let device: SearchDevice
    private let reporting: SearchReporting
    private let setup: ReadSetup
    private let marks: FavoriteMarks

    public init(servers: SearchServers, device: SearchDevice, reporting: SearchReporting) {
        self.servers = servers
        self.device = device
        self.reporting = reporting
        let counter = ReadCounter()
        setup = ReadSetup(counter: counter, signals: reporting.signals)
        marks = FavoriteMarks(favorites: servers.collection.favorites, readCounter: counter)
    }

    private var searchAccess: SearchAccess {
        SearchAccess(search: servers.catalog.search, setup: setup)
    }

    private var detailAccess: DetailAccess {
        DetailAccess(detail: servers.catalog.detail, setup: setup)
    }

    private var rowParts: RowParts {
        RowParts(
            marks: marks, library: servers.collection.library, downloads: device.downloads,
            playback: device.playback)
    }

    @MainActor
    private func frame(_ target: DetailTarget) -> DetailFrame {
        frame(target, find: HitResolution.searching(target, in: servers.catalog.search))
    }

    @MainActor
    private func frame(_ target: DetailTarget, find: @escaping HitResolution.Find) -> DetailFrame {
        DetailFrame(
            target: target, search: searchAccess,
            parts: DetailFrame.Parts(
                rows: rowParts, detail: servers.catalog.detail, clock: device.clock),
            find: find)
    }

    @MainActor
    public func makeSearchModel() -> SearchModel {
        SearchModel(search: searchAccess, clock: device.clock, rows: rowParts)
    }

    @MainActor
    public func makeFavoritesModel() -> FavoritesModel {
        FavoritesModel(marks: marks, signals: reporting.signals)
    }

    @MainActor
    public func makeTopMatch() -> TopMatchModel {
        TopMatchModel(search: searchAccess)
    }

    @MainActor
    public func makeTrackDetail(_ target: DetailTarget) -> TrackDetailModel {
        TrackDetailModel(
            frame: frame(target),
            wrongAlbum: WrongAlbumModel(
                detail: detailAccess, clock: device.clock, eventID: reporting.makeEventID()))
    }

    @MainActor
    public func makeAlbumDetail(_ target: DetailTarget) -> AlbumDetailModel {
        AlbumDetailModel(
            frame: frame(
                target, find: HitResolution.readingAlbum(of: target, from: servers.catalog.detail)),
            detail: detailAccess, library: servers.collection.library)
    }

    @MainActor
    public func makeArtistDetail(_ target: DetailTarget) -> ArtistDetailModel {
        ArtistDetailModel(frame: frame(target), detail: detailAccess)
    }

    @MainActor
    public func makeUnreleasedList(_ target: DetailTarget) -> UnreleasedListModel {
        UnreleasedListModel(frame: frame(target), detail: detailAccess, clock: device.clock)
    }
}
