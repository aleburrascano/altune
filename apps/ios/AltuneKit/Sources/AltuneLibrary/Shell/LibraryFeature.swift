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
    let playback: any LibraryPlayback

    public init(
        servers: LibraryServers,
        clock: any WallClock,
        newKey: @escaping @Sendable () -> String,
        playback: any LibraryPlayback = NoLibraryPlayback()
    ) {
        self.servers = servers
        self.clock = clock
        self.newKey = newKey
        self.playback = playback
    }

    @MainActor
    public func makeLibraryModel() -> LibraryModel {
        LibraryModel(feature: self)
    }

    /// The library tracks of one album or artist, from the `identityKey` of its group, or of the
    /// whole library under a search.
    @MainActor
    public func makeTrackList(scope: TrackScope, query: String = "") -> TrackListModel {
        TrackListModel(
            feature: self, scope: scope, query: LibraryText.searchable(query), sort: nil)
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
    public func makePlaybackActions() -> PlaybackActions {
        PlaybackActions(playback: playback)
    }

    @MainActor
    public func makePlaylistsModel() -> PlaylistsModel {
        PlaylistsModel(server: servers.playlists, newKey: newKey)
    }

    /// One playlist's page. `playlists` is the model of the list the person came from, so a
    /// rename, add, remove or delete shows there too.
    @MainActor
    public func makePlaylistDetail(id: String, playlists: PlaylistsModel) -> PlaylistDetailModel {
        PlaylistDetailModel(
            id: id,
            server: servers.playlists,
            library: servers.library,
            playlists: playlists,
            clock: clock,
            playback: makePlaybackActions()
        )
    }

    @MainActor
    public func makeAddTracks(to page: PlaylistDetailModel) -> AddTracksModel {
        AddTracksModel(feature: self, page: page)
    }

    @MainActor
    public func makeFeaturing(_ artist: FeaturedArtist) -> FeaturingModel {
        FeaturingModel(
            artist: artist, library: servers.library, clock: clock,
            playback: makePlaybackActions())
    }

    @MainActor
    public func makeMaintenanceModel() -> MaintenanceModel {
        MaintenanceModel(server: servers.maintenance)
    }
}
