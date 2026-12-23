import AltuneShared
import Foundation

public struct SearchServers: Sendable {
    package let search: any SearchServer
    package let detail: any DetailServer
    package let favorites: any FavoritesServer
    package let library: any LibraryServer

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
    let readCounter: ReadCounter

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
        let readCounter = ReadCounter()
        self.readCounter = readCounter
        marks = FavoriteMarks(favorites: servers.favorites, readCounter: readCounter)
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
        TopMatchModel(search: servers.search, readCounter: readCounter)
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
