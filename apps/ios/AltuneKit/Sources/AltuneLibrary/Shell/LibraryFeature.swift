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

public struct LibraryFeature: Sendable {
    let servers: LibraryServers
    let clock: any WallClock
    let newKey: @Sendable () -> String
    let downloads: any LibraryDownloads
    let playback: any LibraryPlayback
    let signals: LibrarySignals

    public init(
        servers: LibraryServers,
        downloads: any LibraryDownloads,
        clock: any WallClock,
        newKey: @escaping @Sendable () -> String,
        playback: any LibraryPlayback = NoLibraryPlayback(),
        signals: LibrarySignals = .silent
    ) {
        self.servers = servers
        self.downloads = downloads
        self.clock = clock
        self.newKey = newKey
        self.playback = playback
        self.signals = signals
    }

    @MainActor
    public func makeLibraryModel() -> LibraryModel {
        LibraryModel(feature: self)
    }

    @MainActor
    public func makeTrackList(scope: TrackScope, query: String = "") -> TrackListModel {
        TrackListModel(
            feature: self, scope: scope, query: LibraryText.searchable(query), sort: nil)
    }

    @MainActor
    public func makeTrackActions() -> TrackActions {
        TrackActions(library: servers.library, downloads: downloads)
    }

    @MainActor
    public func makeTrackSelection() -> TrackSelection {
        TrackSelection(library: servers.library, clock: clock, signals: signals)
    }

    @MainActor
    public func makePlaybackActions() -> PlaybackActions {
        PlaybackActions(playback: playback)
    }

    @MainActor
    public func makePlaylistsModel() -> PlaylistsModel {
        PlaylistsModel(server: servers.playlists, newKey: newKey, signals: signals)
    }

    @MainActor
    public func makePlaylistDetail(id: String, playlists: PlaylistsModel) -> PlaylistDetailModel {
        PlaylistDetailModel(
            id: id,
            server: servers.playlists,
            playlists: playlists,
            clock: clock,
            actions: makeTrackActions(),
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
            actions: makeTrackActions(), playback: makePlaybackActions())
    }

    @MainActor
    public func makeMaintenanceModel() -> MaintenanceModel {
        MaintenanceModel(server: servers.maintenance)
    }
}
