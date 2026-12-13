import AltuneShared
import Foundation

public struct SearchServers: Sendable {
    public let search: any SearchServer
    public let detail: any DetailServer
    public let favorites: any FavoritesServer
    public let library: any LibraryServer

    public init(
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
    let makeEventID: @Sendable () -> String
    let signals: SearchSignals

    public init(
        servers: SearchServers,
        playback: any PlaybackPort = PlayerComingSoon(),
        clock: any WallClock,
        signals: SearchSignals = .silent,
        makeEventID: @escaping @Sendable () -> String = { UUID().uuidString }
    ) {
        self.servers = servers
        self.playback = playback
        self.clock = clock
        self.signals = signals
        self.makeEventID = makeEventID
    }

    @MainActor
    func makeRowActions(searchID: String? = nil) -> RowActions {
        let actions = RowActions(
            favorites: servers.favorites,
            library: servers.library,
            playback: playback
        )
        actions.originID = { searchID }
        actions.signals = signals
        return actions
    }

    @MainActor
    public func makeSearchModel() -> SearchModel {
        SearchModel(feature: self)
    }

    @MainActor
    public func makeFavoritesModel() -> FavoritesModel {
        FavoritesModel(favorites: servers.favorites)
    }

    @MainActor
    public func makeTopMatch() -> TopMatchModel {
        TopMatchModel(search: servers.search)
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
