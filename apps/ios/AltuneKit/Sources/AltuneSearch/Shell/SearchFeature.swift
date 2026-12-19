import AltuneShared
import Foundation

public struct SearchServers: Sendable {
    public let search: any SearchServer
    public let detail: any DetailServer
    public let favorites: any FavoritesServer
    public let library: any LibraryServer

    package init(
        search: any SearchServer,
        detail: any DetailServer,
        favorites: any FavoritesServer,
        library: any LibraryServer
    ) {
        self.search = search
        self.detail = detail
        self.favorites = favorites
        self.library = library
    }
}

public struct SearchFeature: Sendable {
    let servers: SearchServers
    let playback: any PlaybackPort
    let clock: any WallClock
    let makeEventID: @Sendable () -> EventID
    let signals: SearchSignals
    let marks: FavoriteMarks
    let readClock: ReadClock

    public init(
        servers: SearchServers,
        playback: any PlaybackPort,
        clock: any WallClock,
        signals: SearchSignals,
        makeEventID: @escaping @Sendable () -> EventID
    ) {
        self.servers = servers
        self.playback = playback
        self.clock = clock
        self.signals = signals
        self.makeEventID = makeEventID
        let readClock = ReadClock()
        self.readClock = readClock
        marks = FavoriteMarks(favorites: servers.favorites, readClock: readClock)
    }

    @MainActor
    func makeRowActions(searchID: SearchID? = nil) -> RowActions {
        RowActions(
            marks: marks,
            library: servers.library,
            playback: playback,
            signals: signals,
            readClock: readClock,
            originID: { searchID }
        )
    }

    @MainActor
    public func makeSearchModel() -> SearchModel {
        SearchModel(feature: self)
    }

    @MainActor
    public func makeFavoritesModel() -> FavoritesModel {
        FavoritesModel(marks: marks, signals: signals)
    }

    @MainActor
    public func makeTopMatch() -> TopMatchModel {
        TopMatchModel(search: servers.search, readClock: readClock)
    }

    @MainActor
    public func makeTrackDetail(_ target: DetailTarget) -> TrackDetailModel {
        TrackDetailModel(target: target, feature: self)
    }

    @MainActor
    public func makeAlbumDetail(_ target: DetailTarget) -> AlbumDetailModel {
        AlbumDetailModel(target: target, feature: self)
    }

    @MainActor
    public func makeArtistDetail(_ target: DetailTarget) -> ArtistDetailModel {
        ArtistDetailModel(target: target, feature: self)
    }

    @MainActor
    public func makeUnreleasedList(_ target: DetailTarget) -> UnreleasedListModel {
        UnreleasedListModel(target: target, feature: self)
    }
}
