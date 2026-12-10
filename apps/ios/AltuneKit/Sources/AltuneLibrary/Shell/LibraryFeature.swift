import AltuneShared

public struct LibraryServers: Sendable {
    public let library: any LibraryContentServer
    public let playlists: any PlaylistsServer
    public let maintenance: any MaintenanceServer

    public init(
        library: any LibraryContentServer,
        playlists: any PlaylistsServer,
        maintenance: any MaintenanceServer
    ) {
        self.library = library
        self.playlists = playlists
        self.maintenance = maintenance
    }
}

/// The one place the screens get their models from.
public struct LibraryFeature: Sendable {
    let servers: LibraryServers
    let clock: any WallClock
    let newKey: @Sendable () -> String

    public init(
        servers: LibraryServers,
        clock: any WallClock,
        newKey: @escaping @Sendable () -> String
    ) {
        self.servers = servers
        self.clock = clock
        self.newKey = newKey
    }

    @MainActor
    public func makeLibraryModel() -> LibraryModel {
        LibraryModel(feature: self)
    }

    /// The library tracks of one album or artist, from the `identityKey` of its group.
    @MainActor
    public func makeTrackList(scope: TrackScope) -> TrackListModel {
        TrackListModel(
            scope: scope, query: "", sort: nil, library: servers.library, clock: clock)
    }

    @MainActor
    public func makeTrackActions() -> TrackActions {
        TrackActions(library: servers.library)
    }

    @MainActor
    public func makeTrackSelection() -> TrackSelection {
        TrackSelection(library: servers.library, clock: clock)
    }

    @MainActor
    public func makePlaylistsModel() -> PlaylistsModel {
        PlaylistsModel(server: servers.playlists, newKey: newKey)
    }

    @MainActor
    public func makePlaylistDetail(id: String) -> PlaylistDetailModel {
        PlaylistDetailModel(id: id, server: servers.playlists)
    }

    @MainActor
    public func makeFeaturing(_ artist: FeaturedArtist) -> FeaturingModel {
        FeaturingModel(artist: artist, library: servers.library)
    }

    @MainActor
    public func makeMaintenanceModel() -> MaintenanceModel {
        MaintenanceModel(server: servers.maintenance)
    }
}
